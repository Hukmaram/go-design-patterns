//Create new objects by copying existing ones.
//Use: Caching configs, cloning objects quickly.

package patterns

type Document struct {
	Text string
}

// Clone method
func (d *Document) Clone() *Document {
	return &Document{Text: d.Text} // copy values
}
