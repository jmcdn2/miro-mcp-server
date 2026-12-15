package miro

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// directionClient captures the create body and answers with the given direction.
func directionClient(t *testing.T, answered string, got *map[string]interface{}) *Client {
	t.Helper()
	return newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(got); err != nil {
				t.Errorf("decode body: %v", err)
			}
		}
		node := mindmapNodeWire("n1", "Left", false, "root1")
		if answered != "" {
			node["data"].(map[string]interface{})["direction"] = answered
		}
		writeJSON(w, node)
	})
}

func createDirected(c *Client, parent, direction string) (CreateMindmapNodeResult, error) {
	return c.CreateMindmapNode(context.Background(), CreateMindmapNodeArgs{
		BoardID: "board123", Content: "Left", ParentID: parent, Direction: direction,
	})
}

func TestCreateMindmapNode_SendsDirection(t *testing.T) {
	var body map[string]interface{}
	result, err := createDirected(directionClient(t, "start", &body), "root1", "start")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, _ := body["data"].(map[string]interface{})
	checkMindmapField(t, "data.direction", data["direction"], interface{}("start"))
	checkMindmapField(t, "Direction", result.Direction, "start")
	checkMindmapField(t, "warning", strings.Contains(result.Message, "WARNING"), false)
}

func TestCreateMindmapNode_OmitsDirectionByDefault(t *testing.T) {
	var body map[string]interface{}
	if _, err := createDirected(directionClient(t, "end", &body), "root1", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, _ := body["data"].(map[string]interface{})
	_, present := data["direction"]
	checkMindmapField(t, "data.direction present", present, false)
}

// Direction is undocumented on create, so a side Miro did not apply must be
// reported rather than passed off as success.
func TestCreateMindmapNode_WarnsWhenDirectionNotApplied(t *testing.T) {
	for _, answered := range []string{"end", ""} {
		var body map[string]interface{}
		result, err := createDirected(directionClient(t, answered, &body), "root1", "start")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		checkMindmapField(t, "Direction", result.Direction, answered)
		checkMindmapField(t, "warning", strings.Contains(result.Message, "WARNING"), true)
	}
}

func TestCreateMindmapNode_RejectsInvalidDirection(t *testing.T) {
	client := newTestClientWithServer("http://localhost")
	if _, err := createDirected(client, "root1", "left"); err == nil || !strings.Contains(err.Error(), "invalid direction") {
		t.Errorf("err = %v, want invalid direction", err)
	}
	if _, err := createDirected(client, "", "start"); err == nil || !strings.Contains(err.Error(), "requires parent_id") {
		t.Errorf("err = %v, want requires parent_id", err)
	}
}

func TestGetMindmapNode_ReturnsDirection(t *testing.T) {
	var body map[string]interface{}
	result, err := directionClient(t, "start", &body).GetMindmapNode(context.Background(), GetMindmapNodeArgs{BoardID: "board123", NodeID: "n1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkMindmapField(t, "Direction", result.Direction, "start")
}

func TestListMindmapNodes_ReturnsDirection(t *testing.T) {
	node := mindmapNodeWire("n1", "Left", false, "root1")
	node["data"].(map[string]interface{})["direction"] = "start"
	client := newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, mindmapListPayload("", node))
	})
	result, err := client.ListMindmapNodes(context.Background(), ListMindmapNodesArgs{BoardID: "board123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkMindmapField(t, "count", len(result.Nodes), 1)
	checkMindmapField(t, "Direction", result.Nodes[0].Direction, "start")
}
