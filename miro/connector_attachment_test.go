package miro

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestBranchAttachment(t *testing.T) {
	for _, pair := range [][2]string{{"left", "right"}, {"right", "left"}, {"top", "bottom"}, {"bottom", "top"}, {"auto", "auto"}, {"", ""}} {
		t.Run(pair[0]+"-"+pair[1], func(t *testing.T) {
			args := CreateConnectorArgs{StartItemID: "a", EndItemID: "b", StartSnapTo: pair[0], EndSnapTo: pair[1]}
			body, err := buildCreateConnectorBody(args)
			if err != nil {
				t.Fatal(err)
			}
			for i, key := range []string{"startItem", "endItem"} {
				want := map[string]interface{}{"id": []string{"a", "b"}[i]}
				if pair[i] != "" {
					want["snapTo"] = pair[i]
				}
				if !reflect.DeepEqual(body[key], want) {
					t.Fatalf("%s: %#v", key, body)
				}
			}
		})
	}
}

func TestAttachmentUpdate(t *testing.T) {
	var a UpdateConnectorArgs
	if err := json.Unmarshal([]byte(`{"end_position":{"x":"100%","y":"37.5%"}}`), &a); err != nil {
		t.Fatal(err)
	}
	body, err := buildUpdateConnectorBody(a)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(body)
	if err != nil || string(data) != `{"endItem":{"position":{"x":"100%","y":"37.5%"}}}` {
		t.Fatalf("%s %v", data, err)
	}
	body, err = buildUpdateConnectorBody(UpdateConnectorArgs{StartSnapTo: "left", EndSnapTo: "right"})
	if err != nil || len(body) != 2 {
		t.Fatalf("%v %v", body, err)
	}
	body, err = buildUpdateConnectorBody(UpdateConnectorArgs{Style: "curved"})
	if err != nil || len(body) != 1 || body["shape"] != "curved" {
		t.Fatalf("%v %v", body, err)
	}
}

func TestAttachmentValidation(t *testing.T) {
	pos := &ConnectorAnchor{X: "0%", Y: "50%"}
	for _, args := range []CreateConnectorArgs{
		{StartSnapTo: "left", StartPosition: pos},
		{EndSnapTo: "middle"},
		{StartPosition: &ConnectorAnchor{X: "-1%", Y: "10%"}},
		{EndPosition: &ConnectorAnchor{X: "101%", Y: "20%"}},
		{EndPosition: &ConnectorAnchor{X: "0%"}},
	} {
		if _, err := buildCreateConnectorBody(args); err == nil {
			t.Errorf("accepted %+v", args)
		}
	}
	if _, err := buildUpdateConnectorBody(UpdateConnectorArgs{EndSnapTo: "auto", EndPosition: pos}); err == nil {
		t.Fatal("accepted conflicting update")
	}
	if _, err := buildCreateConnectorBody(CreateConnectorArgs{StartPosition: pos, EndSnapTo: "right"}); err != nil {
		t.Fatal(err)
	}
}

func TestAttachmentHTTP(t *testing.T) {
	client := newConnectorTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		switch r.Method {
		case http.MethodPost:
			if !reflect.DeepEqual(body["startItem"], map[string]interface{}{"id": "a", "snapTo": "left"}) || !reflect.DeepEqual(body["endItem"], map[string]interface{}{"id": "b", "snapTo": "right"}) {
				t.Errorf("unexpected POST %v", body)
			}
		case http.MethodPatch:
			if len(body) != 1 || !reflect.DeepEqual(body["endItem"], map[string]interface{}{"snapTo": "auto"}) {
				t.Errorf("unexpected PATCH %v", body)
			}
		default:
			t.Errorf("unexpected method %q", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"conn123"}`))
	})
	c, err := client.CreateConnector(t.Context(), CreateConnectorArgs{BoardID: "board123", StartItemID: "a", EndItemID: "b", StartSnapTo: "left", EndSnapTo: "right"})
	if err != nil || c.ID != "conn123" {
		t.Fatalf("%v %v", c, err)
	}
	_, err = client.UpdateConnector(t.Context(), UpdateConnectorArgs{BoardID: "board123", ConnectorID: c.ID, EndSnapTo: "auto"})
	if err != nil {
		t.Fatal(err)
	}
}
