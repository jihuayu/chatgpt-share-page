package renderer

import (
	"bytes"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// staticHTML inlines embedded srcdoc markup before applying the same strict
// sanitizer used for message content. Scripts, styles and event handlers are
// removed and embedded documents cannot execute.
func (r *Renderer) staticHTML(source string) (string, error) {
	context := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := xhtml.ParseFragment(strings.NewReader(source), context)
	if err != nil {
		return "", err
	}
	var inline func(*xhtml.Node, int)
	inline = func(node *xhtml.Node, depth int) {
		if depth > 4 {
			return
		}
		if node.Type == xhtml.ElementNode && node.Data == "iframe" {
			var doc string
			for _, a := range node.Attr {
				if a.Key == "srcdoc" {
					doc = a.Val
					break
				}
			}
			node.Data = "div"
			node.DataAtom = atom.Div
			node.Attr = nil
			for node.FirstChild != nil {
				node.RemoveChild(node.FirstChild)
			}
			if doc != "" {
				fragments, parseErr := xhtml.ParseFragment(strings.NewReader(doc), context)
				if parseErr == nil {
					for _, child := range fragments {
						node.AppendChild(child)
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			inline(child, depth+1)
		}
	}
	var out bytes.Buffer
	for _, node := range nodes {
		inline(node, 0)
		if err := xhtml.Render(&out, node); err != nil {
			return "", err
		}
	}
	return r.policy.Sanitize(out.String()), nil
}
