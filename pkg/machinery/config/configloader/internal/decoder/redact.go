// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package decoder

import (
	"errors"

	"github.com/siderolabs/gen/xyaml"
	yaml "go.yaml.in/yaml/v4"
)

// RedactedValue replaces scalar values in error messages produced while decoding.
const RedactedValue = "<redacted>"

// errUnknownKeys is returned if unknown keys were found, but the redacted check could not describe them.
var errUnknownKeys = errors.New("unknown keys found during decoding")

// checkUnknownKeys wraps xyaml.CheckUnknownKeys, making sure that the returned error doesn't contain any values from the manifest.
//
// xyaml.CheckUnknownKeys reports the whole unknown subtree (including values and comments) in the error message,
// and machine configuration documents contain secrets, so a misplaced or misspelled key holding a secret
// would end up in logs, events, and API responses.
//
// Detection is always done against the original manifest, while the error message is built from a redacted copy of it.
func checkUnknownKeys(target any, manifest *yaml.Node) error {
	if err := xyaml.CheckUnknownKeys(target, manifest); err == nil {
		return nil
	}

	if err := xyaml.CheckUnknownKeys(target, redactNode(manifest, map[*yaml.Node]*yaml.Node{})); err != nil {
		return err
	}

	// should never happen, as the redacted copy has the same set of keys
	return errUnknownKeys
}

// redactNode returns a deep copy of the node with all scalar values replaced and all comments stripped.
//
// Mapping keys are preserved, so that the structure of the document stays the same.
func redactNode(node *yaml.Node, seen map[*yaml.Node]*yaml.Node) *yaml.Node {
	if node == nil {
		return nil
	}

	if copied, ok := seen[node]; ok {
		return copied
	}

	copied := &yaml.Node{
		Kind:   node.Kind,
		Style:  node.Style,
		Tag:    node.Tag,
		Value:  node.Value,
		Anchor: node.Anchor,
		Line:   node.Line,
		Column: node.Column,
	}

	seen[node] = copied

	copied.Alias = redactNode(node.Alias, seen)

	switch node.Kind { //nolint:exhaustive
	case yaml.ScalarNode:
		// all scalars are redacted (including nulls): xyaml.CheckUnknownKeys mutates node tags, so the original tag
		// can't be relied upon, and an explicitly tagged value (e.g. `!!null <secret>`) might still carry a secret
		copied.Tag = "!!str"
		copied.Style = 0
		copied.Value = RedactedValue
	case yaml.MappingNode:
		copied.Content = make([]*yaml.Node, len(node.Content))

		for i, child := range node.Content {
			if i%2 == 0 {
				// keys are kept as is (without comments)
				copied.Content[i] = stripComments(child, seen)

				continue
			}

			copied.Content[i] = redactNode(child, seen)
		}
	default:
		if node.Content != nil {
			copied.Content = make([]*yaml.Node, len(node.Content))

			for i, child := range node.Content {
				copied.Content[i] = redactNode(child, seen)
			}
		}
	}

	return copied
}

// stripComments returns a copy of a mapping key node without comments.
//
// Complex (non-scalar) keys are redacted the same way as values.
func stripComments(node *yaml.Node, seen map[*yaml.Node]*yaml.Node) *yaml.Node {
	if node.Kind != yaml.ScalarNode {
		return redactNode(node, seen)
	}

	copied := *node

	copied.HeadComment = ""
	copied.LineComment = ""
	copied.FootComment = ""

	return &copied
}
