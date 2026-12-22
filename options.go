package pongo2

// Options allow you to change the behavior of template-engine. You can change
// the options before calling the Execute method.
type Options struct {
	// If this is set to true the first newline after a block is removed (block,
	// not variable tag!). Defaults to false.
	TrimBlocks bool

	// If this is set to true leading spaces and tabs are stripped from the
	// start of a line to a block. Defaults to false
	LStripBlocks bool

	// TrimWhitespace removes the whitespace that HTML does not need, such as between tags, and shortens the rest to
	// one space. Quoted text, such as attribute values, and verbatim blocks keep theirs. Also inside <pre> and <script>.
	TrimWhitespace bool
}

func newOptions() *Options {
	return &Options{
		TrimBlocks:   false,
		LStripBlocks: false,
	}
}

// Update updates this options from another options.
func (opt *Options) Update(other *Options) *Options {
	if opt == nil || other == nil {
		return opt
	}
	opt.TrimBlocks = other.TrimBlocks
	opt.LStripBlocks = other.LStripBlocks
	opt.TrimWhitespace = other.TrimWhitespace

	return opt
}
