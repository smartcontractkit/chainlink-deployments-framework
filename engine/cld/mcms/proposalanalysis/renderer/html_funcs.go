package renderer

import (
	"encoding/hex"
	"fmt"
	"html"
	"strings"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer/annotation"
)

// Helpers for the templates' HTML tables. GitHub ends an HTML block at a blank
// line, so output must not contain one. All values are escaped.

// htmlCode renders s as <code>, or as <pre> when it spans lines.
func htmlCode(s string) string {
	if !strings.Contains(s, "\n") {
		return "<code>" + html.EscapeString(s) + "</code>"
	}

	return "<pre>" + strings.ReplaceAll(html.EscapeString(s), "\n", "&#10;") + "</pre>"
}

// isNestedParam reports whether a parameter value is a struct or array.
func isNestedParam(param analyzer.AnalyzedParameter) bool {
	return paramValueTree(param).Kind != valueKindLeaf
}

// htmlValue renders a struct or array as nested tables.
func htmlValue(param analyzer.AnalyzedParameter) string {
	placed, _ := splitParamAnnotations(param)

	return htmlValueNode(paramValueTree(param), "", placed)
}

// htmlLeafNote renders the path annotations about a whole leaf parameter, to
// follow its value.
func htmlLeafNote(param analyzer.AnalyzedParameter) string {
	placed, _ := splitParamAnnotations(param)

	return htmlPlaced(placed[""])
}

// paramNotes returns the parameter annotations that are not placed next to a
// value by htmlValue or htmlLeafNote.
func paramNotes(param analyzer.AnalyzedParameter) annotation.Annotations {
	_, rest := splitParamAnnotations(param)

	return rest
}

// splitParamAnnotations separates the annotations whose path names a leaf of
// the parameter value, keyed by that path, from the rest.
func splitParamAnnotations(param analyzer.AnalyzedParameter) (map[string][]string, annotation.Annotations) {
	leaves := map[string]bool{}
	collectLeafPaths(paramValueTree(param), "", leaves)

	placed := map[string][]string{}
	var rest annotation.Annotations
	for _, a := range param.Annotations() {
		pv, ok := a.Value().(annotation.PathValue)
		if !ok || isFrameworkAnnotation(a.Name()) || !leaves[pv.Path] {
			rest = append(rest, a)
			continue
		}
		placed[pv.Path] = append(placed[pv.Path], formatValue(pv.Value))
	}

	return placed, rest
}

func collectLeafPaths(n valueNode, path string, out map[string]bool) {
	switch n.Kind {
	case valueKindLeaf:
		out[path] = true
	case valueKindStruct:
		for _, f := range n.Fields {
			collectLeafPaths(f.Value, fieldPath(path, f.Name), out)
		}
	case valueKindArray:
		for i, item := range n.Items {
			collectLeafPaths(item, fmt.Sprintf("%s[%d]", path, i), out)
		}
	}
}

func fieldPath(path, name string) string {
	if path == "" {
		return name
	}

	return path + "." + name
}

// htmlPlaced renders annotations placed next to a value.
func htmlPlaced(values []string) string {
	if len(values) == 0 {
		return ""
	}

	return " <sub>" + html.EscapeString(strings.Join(values, " · ")) + "</sub>"
}

func htmlValueNode(n valueNode, path string, placed map[string][]string) string {
	switch n.Kind {
	case valueKindLeaf:
		return htmlCode(n.Leaf) + htmlPlaced(placed[path])
	case valueKindStruct:
		if len(n.Fields) == 0 {
			return "<code>{}</code>"
		}
		var b strings.Builder
		b.WriteString("<table>")
		for _, f := range n.Fields {
			name := "<b>" + html.EscapeString(f.Name) + "</b>"
			if f.Type != "" {
				name += htmlTypeTag(f.Type)
			}
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td></tr>", name, htmlValueNode(f.Value, fieldPath(path, f.Name), placed))
		}
		b.WriteString("</table>")

		return b.String()
	case valueKindArray:
		if len(n.Items) == 0 {
			return "<code>[]</code>"
		}
		var b strings.Builder
		b.WriteString("<table>")
		for i, item := range n.Items {
			fmt.Fprintf(&b, "<tr><td>%d</td><td>%s</td></tr>", i, htmlValueNode(item, fmt.Sprintf("%s[%d]", path, i), placed))
		}
		b.WriteString("</table>")

		return b.String()
	}

	return ""
}

// txField is a row of the transaction table.
type txField struct {
	Name  string
	Value string // HTML
}

// txDetails returns the native value and EVM calldata rows.
func txDetails(call analyzer.AnalyzedCall) []txField {
	var rows []txField
	fields := call.AdditionalFields()

	if v, ok := fields["value"]; ok && v != nil {
		rows = append(rows, txField{Name: "Value", Value: htmlCode(commaGrouped(v))})
	}

	if _, isSolana := fields["accounts"]; !isSolana && len(call.Data()) > 0 {
		data := call.Data()
		desc := fmt.Sprintf("%d bytes", len(data))
		if len(data) >= 4 { //nolint:mnd // EVM function selector length
			desc = fmt.Sprintf("selector <code>0x%s</code> · %s", hex.EncodeToString(data[:4]), desc)
		}
		rows = append(rows, txField{Name: "Calldata", Value: desc})
	}

	return rows
}

// solanaAccount is a row of the accounts table.
type solanaAccount struct {
	Index    int
	PubKey   string
	Writable bool
	Signer   bool
	Inputs   []string // inputs whose value is this account
}

// solanaAccounts reads the accounts from additionalFields.
func solanaAccounts(call analyzer.AnalyzedCall) []solanaAccount {
	raw, ok := call.AdditionalFields()["accounts"].([]any)
	if !ok {
		return nil
	}

	inputsByValue := map[string][]string{}
	for _, in := range call.Inputs() {
		v := strings.TrimSpace(formatValue(in.Value()))
		inputsByValue[v] = append(inputsByValue[v], in.Name())
	}

	accounts := make([]solanaAccount, 0, len(raw))
	for i, a := range raw {
		m, ok := a.(map[string]any)
		if !ok {
			continue
		}
		pk, _ := m["PublicKey"].(string)
		w, _ := m["IsWritable"].(bool)
		s, _ := m["IsSigner"].(bool)
		accounts = append(accounts, solanaAccount{Index: i, PubKey: pk, Writable: w, Signer: s, Inputs: inputsByValue[pk]})
	}

	return accounts
}

// accountRole renders the writable and signer flags.
func accountRole(a solanaAccount) string {
	var parts []string
	if a.Writable {
		parts = append(parts, "<b>WRITE</b>")
	}
	if a.Signer {
		parts = append(parts, "<b>SIGN</b>")
	}
	if len(parts) == 0 {
		return "read-only"
	}

	return strings.Join(parts, ", ")
}

func htmlEscape(s string) string { return html.EscapeString(s) }

// maxInlineTypeLen is the longest type shown next to its name. GitHub's <sub>
// has line-height 0, so a wrapping type would overlap the name.
const maxInlineTypeLen = 30

// htmlTypeTag renders a type after a name: small inline code, or on its own
// line when long. GitHub drops <wbr> and wraps code only at spaces, so long
// types get a space after each comma.
func htmlTypeTag(s string) string {
	if len(s) > maxInlineTypeLen {
		return "<br><code>" + strings.ReplaceAll(html.EscapeString(s), ",", ", ") + "</code>"
	}

	return " <sub><code>" + html.EscapeString(s) + "</code></sub>"
}

// alertKind maps severity and risk to a GitHub alert type, or "" for none.
func alertKind(severity, risk any) string {
	switch {
	case severity == string(annotation.SeverityError) || risk == string(annotation.RiskHigh):
		return "CAUTION"
	case severity == string(annotation.SeverityWarning) || risk == string(annotation.RiskMedium):
		return "WARNING"
	case severity != nil || risk != nil:
		return "NOTE"
	}

	return ""
}

// mdEscapeHTML escapes "&" and "<", enough to keep HTML out of markdown text.
func mdEscapeHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(s)
}

func joinEscaped(items []string, sep string) string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = html.EscapeString(s)
	}

	return strings.Join(out, sep)
}

// htmlDiffSides renders the old and new sides of a diff annotation.
func htmlDiffSides(dv annotation.DiffValue) [2]string {
	return [2]string{
		htmlCode(formatDiffSide(dv.Old, dv.ValueType)),
		htmlCode(formatDiffSide(dv.New, dv.ValueType)),
	}
}
