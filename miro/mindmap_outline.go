package miro

import (
	"context"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"
)

// The REST API draws the line of a left-hand mindmap branch as if it were on
// the right, and offers no way to correct it. CreateMindmap therefore leaves
// the outline in a single marked card, which the board app in mindmapapp
// replaces with a native mind map through the Web SDK.

// mindmapCardMark ends the title of such a card. It is invisible, and must
// match MARK in mindmapapp/static/mindmap.mjs.
const mindmapCardMark = "⁣‌⁣"

const (
	maxMindmapNodes       = 200
	maxMindmapDescription = 6000
	maxMindmapTitle       = 80
)

// CreateMindmapArgs contains parameters for creating a whole mind map.
type CreateMindmapArgs struct {
	BoardID string  `json:"board_id" jsonschema:"Board ID"`
	Outline string  `json:"outline" jsonschema:"The map as text, one node per line. Line 1 is the central idea. Main branches start at column 0, optionally prefixed with '< ' (left) or '> ' (right). Sub-branches are indented two spaces per level."`
	X       float64 `json:"x,omitempty" jsonschema:"X position of the central idea"`
	Y       float64 `json:"y,omitempty" jsonschema:"Y position of the central idea"`
}

// CreateMindmapResult describes the pending mind map.
type CreateMindmapResult struct {
	PlaceholderID string `json:"placeholder_id"`
	ItemURL       string `json:"item_url,omitempty"`
	Nodes         int    `json:"nodes"`
	LeftBranches  int    `json:"left_branches"`
	RightBranches int    `json:"right_branches"`
	Message       string `json:"message"`
}

// cardCreator is the part of MiroClient that CreateMindmap needs.
type cardCreator interface {
	CreateCard(ctx context.Context, args CreateCardArgs) (CreateCardResult, error)
}

// CreateMindmapWith returns the miro_create_mindmap method on top of a client.
func CreateMindmapWith(client cardCreator) func(context.Context, CreateMindmapArgs) (CreateMindmapResult, error) {
	return func(ctx context.Context, args CreateMindmapArgs) (CreateMindmapResult, error) {
		outline, err := parseMindmapOutline(args.Outline)
		if err != nil {
			return CreateMindmapResult{}, err
		}
		description := outline.description()
		if n := utf8.RuneCountInString(description); n > maxMindmapDescription {
			return CreateMindmapResult{}, fmt.Errorf("outline is too long: %d of %d characters once formatted; split it into two maps", n, maxMindmapDescription)
		}
		title := []rune(outline.root)
		if len(title) > maxMindmapTitle {
			title = append(title[:maxMindmapTitle], '…')
		}
		card, err := client.CreateCard(ctx, CreateCardArgs{
			BoardID:     args.BoardID,
			Title:       "Mapa mental: " + html.EscapeString(string(title)) + mindmapCardMark,
			Description: description,
			X:           args.X,
			Y:           args.Y,
		})
		if err != nil {
			return CreateMindmapResult{}, err
		}
		left := outline.leftBranches()
		return CreateMindmapResult{
			PlaceholderID: card.ID,
			ItemURL:       BuildItemURL(args.BoardID, card.ID),
			Nodes:         outline.nodes,
			LeftBranches:  left,
			RightBranches: len(outline.branches) - left,
			Message: fmt.Sprintf("Mind map with %d nodes is pending as a card. It becomes a native mind map a few seconds after the board is open in Miro with the 'Mapas do MCP' app installed. Until then miro_list_mindmap_nodes does not show it.",
				outline.nodes),
		}, nil
	}
}

// mindmapLine is one node below a main branch.
type mindmapLine struct {
	depth int
	text  string
}

// mindmapBranch is a main branch with its descendants in reading order.
type mindmapBranch struct {
	side  string // "<", ">" or "" while undecided
	text  string
	lines []mindmapLine
}

type mindmapOutline struct {
	root     string
	branches []mindmapBranch
	nodes    int
}

// parseMindmapOutline validates the outline and decides the side of every
// branch that does not state one.
func parseMindmapOutline(text string) (mindmapOutline, error) {
	var out mindmapOutline
	previous := 0
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\t", "  "), "\n") {
		content := strings.TrimSpace(raw)
		if content == "" {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		out.nodes++
		if out.nodes > maxMindmapNodes {
			return out, fmt.Errorf("outline has more than %d nodes; split it into two maps", maxMindmapNodes)
		}
		if out.root == "" {
			if indent != 0 {
				return out, fmt.Errorf("outline line %d: the central idea must not be indented", i+1)
			}
			out.root = content
			continue
		}
		depth := indent / 2
		if indent%2 != 0 || depth > previous+1 || (depth > 0 && len(out.branches) == 0) {
			return out, fmt.Errorf("outline line %d: indent two spaces per level, one level at a time", i+1)
		}
		previous = depth
		if depth > 0 {
			last := &out.branches[len(out.branches)-1]
			last.lines = append(last.lines, mindmapLine{depth, content})
			continue
		}
		branch := mindmapBranch{text: content}
		if side, rest, ok := strings.Cut(content, " "); ok && (side == "<" || side == ">") {
			branch.side, branch.text = side, strings.TrimSpace(rest)
		}
		out.branches = append(out.branches, branch)
	}
	if len(out.branches) == 0 {
		return out, fmt.Errorf("outline needs a central idea and at least one branch")
	}
	out.balance()
	return out, nil
}

// balance places undecided branches, in order, on the side with fewer nodes.
func (o *mindmapOutline) balance() {
	weight := map[string]int{}
	for _, b := range o.branches {
		weight[b.side] += 1 + len(b.lines)
	}
	for i := range o.branches {
		b := &o.branches[i]
		if b.side != "" {
			continue
		}
		b.side = ">"
		if weight["<"] < weight[">"] {
			b.side = "<"
		}
		weight[b.side] += 1 + len(b.lines)
	}
}

func (o *mindmapOutline) leftBranches() int {
	n := 0
	for _, b := range o.branches {
		if b.side == "<" {
			n++
		}
	}
	return n
}

// description renders the outline for the card: readable by a person, and
// parsed by mindmapapp/static/mindmap.mjs.
func (o *mindmapOutline) description() string {
	arrows := map[string]string{"<": "← ", ">": "→ "}
	var sb strings.Builder
	line := func(prefix, text string) {
		sb.WriteString("<p>" + prefix + html.EscapeString(text) + "</p>")
	}
	line("", o.root)
	for _, b := range o.branches {
		line(arrows[b.side], b.text)
		for _, l := range b.lines {
			line(strings.Repeat("&nbsp;", 2*l.depth), l.text)
		}
	}
	return sb.String()
}
