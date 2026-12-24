package typography

import "github.com/egoist/mygo/ui"

// ExternalLinkOptions tune an ExternalLink.
type ExternalLinkOptions struct {
	// OnOpen runs once the user opened the URL.
	OnOpen func()
}

// ExternalLink is a link with an arrow nudging on hover.
func ExternalLink[V ui.StringValue](label V, url string, o ExternalLinkOptions) ui.Element {
	need("ExternalLink", "", "label", label)
	return link(label, url, true, o.OnOpen)
}
