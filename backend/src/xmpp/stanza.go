package xmpp

import (
	"bytes"
	"encoding/xml"
	"strings"
)

const (
	Domain    = "prod.ol.epicgames.com"
	MUCDomain = "muc.prod.ol.epicgames.com"
	AdminJID  = "xmpp-admin@prod.ol.epicgames.com"

	nsFraming = "urn:ietf:params:xml:ns:xmpp-framing"
	nsSASL    = "urn:ietf:params:xml:ns:xmpp-sasl"
	nsBind    = "urn:ietf:params:xml:ns:xmpp-bind"
	nsSession = "urn:ietf:params:xml:ns:xmpp-session"
	nsClient  = "jabber:client"
	nsMUCUser = "http://jabber.org/protocol/muc#user"
)

type Node struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Children []Node     `xml:",any"`
	Text     string     `xml:",chardata"`
}

func Parse(data []byte) (*Node, error) {
	var node Node
	if err := xml.Unmarshal(data, &node); err != nil {
		return nil, err
	}
	return &node, nil
}

func (n *Node) Name() string { return n.XMLName.Local }

func (n *Node) Attr(name string) string {
	for _, attr := range n.Attrs {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

func (n *Node) Child(name string) *Node {
	for i := range n.Children {
		if n.Children[i].XMLName.Local == name {
			return &n.Children[i]
		}
	}
	return nil
}

func (n *Node) ChildText(name string) string {
	if child := n.Child(name); child != nil {
		return strings.TrimSpace(child.Text)
	}
	return ""
}

type Element struct {
	name     string
	attrs    [][2]string
	children []*Element
	text     string
	raw      string
}

func E(name string) *Element { return &Element{name: name} }

func (e *Element) A(key, value string) *Element {
	e.attrs = append(e.attrs, [2]string{key, value})
	return e
}

func (e *Element) Add(children ...*Element) *Element {
	e.children = append(e.children, children...)
	return e
}

func (e *Element) T(text string) *Element {
	e.text = text
	return e
}

func Raw(xmlText string) *Element { return &Element{raw: xmlText} }

func escape(value string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(value))
	return buf.String()
}

func (e *Element) String() string {
	if e.raw != "" {
		return e.raw
	}
	var b strings.Builder
	b.WriteString("<" + e.name)
	for _, attr := range e.attrs {
		b.WriteString(" " + attr[0] + `="` + escape(attr[1]) + `"`)
	}
	if len(e.children) == 0 && e.text == "" {
		b.WriteString("/>")
		return b.String()
	}
	b.WriteString(">")
	b.WriteString(escape(e.text))
	for _, child := range e.children {
		b.WriteString(child.String())
	}
	b.WriteString("</" + e.name + ">")
	return b.String()
}

func BareJID(jid string) string {
	if i := strings.Index(jid, "/"); i >= 0 {
		return jid[:i]
	}
	return jid
}

func AccountFromJID(jid string) string {
	bare := BareJID(jid)
	if i := strings.Index(bare, "@"); i >= 0 {
		return bare[:i]
	}
	return bare
}

func ResourceFromJID(jid string) string {
	if i := strings.Index(jid, "/"); i >= 0 {
		return jid[i+1:]
	}
	return ""
}
