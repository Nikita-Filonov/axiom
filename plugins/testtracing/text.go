package testtracing

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

// WriteText writes the current trees in first-event order, including pending
// attempts. The caller owns w and must synchronize shared writers.
func (t *Trace) WriteText(w io.Writer) error {
	if w == nil {
		return errors.New("testtracing: nil writer")
	}
	for _, tree := range t.Trees() {
		if err := tree.writeText(w); err != nil {
			return err
		}
	}
	return nil
}

func (tree Tree) writeText(w io.Writer) error {
	var buf bytes.Buffer
	tree.writeHeader(&buf)
	writeNodes(&buf, tree.Children, "")

	_, err := buf.WriteTo(w)
	return err
}

func (tree Tree) writeHeader(buf *bytes.Buffer) {
	status := cmp.Or(string(tree.Status), "pending")
	buf.WriteString(strings.ToUpper(status))
	if tree.CaseID != "" {
		buf.WriteString("  " + singleLine(tree.CaseID))
	}

	buf.WriteString("  " + singleLine(tree.Name))
	buf.WriteString("  ·  attempt #" + strconv.Itoa(tree.Attempt))
	if tree.Duration > 0 {
		buf.WriteString("  ·  " + formatDuration(tree.Duration))
	}
	buf.WriteByte('\n')
}

func writeNodes(buf *bytes.Buffer, nodes []Node, prefix string) {
	for i, node := range nodes {
		branch, indent := "├── ", "│   "
		if i == len(nodes)-1 {
			branch, indent = "└── ", "    "
		}

		buf.WriteString(prefix + branch)
		node.writeLabel(buf)
		writeNodes(buf, node.Children, prefix+indent)
	}
}

func (n Node) writeLabel(buf *bytes.Buffer) {
	buf.WriteString(singleLine(n.Kind))
	if n.Name != "" {
		buf.WriteString(" " + singleLine(n.Name))
	}
	if n.Message != "" {
		buf.WriteString(" — " + singleLine(n.Message))
	}

	if n.Incomplete {
		buf.WriteString("  (incomplete)")
	} else if n.Duration > 0 {
		buf.WriteString("  (" + formatDuration(n.Duration) + ")")
	}
	buf.WriteByte('\n')
}

func singleLine(value string) string {
	quoted := strconv.Quote(value)
	return quoted[1 : len(quoted)-1]
}

func formatDuration(d time.Duration) string {
	if d >= time.Microsecond {
		d = d.Round(time.Microsecond)
	}
	return d.String()
}
