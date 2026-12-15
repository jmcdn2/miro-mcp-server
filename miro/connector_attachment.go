package miro

import (
	"fmt"
	"regexp"
)

var anchorPercent = regexp.MustCompile(`^([0-9]{1,2}([.][0-9]+)?|100([.]0+)?)%$`)

// applyAttachment preserves omitted endpoints on PATCH and IDs on POST.
func applyAttachment(body map[string]interface{}, key, side string, pos *ConnectorAnchor) error {
	if side == "" && pos == nil {
		return nil
	}
	ep, ok := body[key].(map[string]interface{})
	if !ok {
		ep = make(map[string]interface{})
		body[key] = ep
	}
	if pos != nil {
		if side != "" {
			return fmt.Errorf("%s: choose either snap_to or position", key)
		}
		if !anchorPercent.MatchString(pos.X) || !anchorPercent.MatchString(pos.Y) {
			return fmt.Errorf("%s: position requires x and y from 0%% to 100%%", key)
		}
		ep["position"] = pos
		return nil
	}
	switch side {
	case "auto", "left", "right", "top", "bottom":
		ep["snapTo"] = side
		return nil
	default:
		return fmt.Errorf("%s: invalid snap_to %q", key, side)
	}
}
