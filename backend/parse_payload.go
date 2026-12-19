package main

// parse_payload.go holds the payload parsers that are still to be ported from
// the original 0.0.3rc2 source. Each one logs the first payload it sees so the
// real shape can be read out of the log and turned into a parser.

import (
	"log"
)

var loggedPayloadShapes = map[string]bool{}

// logPayloadShape records the first payload seen for a cmd, for calibration.
func logPayloadShape(tag string, payload []byte) {
	if loggedPayloadShapes[tag] {
		return
	}
	loggedPayloadShapes[tag] = true
	head := payload
	if len(head) > 4000 {
		head = head[:4000]
	}
	log.Printf("[%s] 未识别载荷, 前 %d 字节: %q", tag, len(head), string(head))
}

// -----------------------------------------------------------------------------
// not yet ported (原版 parse.go 里有完整实现，待移植)
// -----------------------------------------------------------------------------

// parsePlayerTeamPayload is 原版 parsePlayerTeamType2 (cmd 5028 / 3686).
func parsePlayerTeamPayload(cmd int, payload []byte) { logPayloadShape("playerteam", payload) }

// parseBuildingPayload is 原版 parseBuildingData (cmd 5026).
func parseBuildingPayload(cmd int, payload []byte) { logPayloadShape("building", payload) }
