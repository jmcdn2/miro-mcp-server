package tools

// Whole mind maps, drawn on the board by the app in mindmapapp.
var mindmapOutlineTools = []ToolSpec{
	{
		Name:     "miro_create_mindmap",
		Method:   "CreateMindmap",
		Title:    "Create Mind Map",
		Category: "create",
		Description: `Create a whole native, editable mind map from a text outline, with branches on both sides. Preferred over miro_create_mindmap_node for any new map.

USE WHEN: "create a mind map about X", "turn these notes into a mind map"

OUTLINE: one node per line. Line 1 is the central idea. Main branches start at column 0; prefix with "< " for left or "> " for right, or omit the prefix to balance automatically. Indent sub-branches two spaces per level. Plain text only. Example:
Launch plan
< Audience
  Current customers
> Channels
  Email
    Newsletter

HOW IT WORKS: leaves one card on the board. The "Mapas do MCP" board app replaces it with the mind map seconds after someone has the board open. Tell the user to open the board.

RETURNS: Card ID and node counts, not mindmap node IDs. After the board was opened, use miro_list_mindmap_nodes to get them.

FAILS WHEN: Wrong indentation, no branches, over 200 nodes or 6000 formatted characters.`,
	},
}
