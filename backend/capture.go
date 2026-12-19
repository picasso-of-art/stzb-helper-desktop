package main

// capture.go is the npcap live-capture pipeline.
//
// Reconstructed from the original 0.0.3rc2 source (global/packet_capture.go and
// packet_runtime_wails.go) and the 0.0.4 binary:
//
//	runNpcap            enumerate devices, one capture goroutine per device
//	captureTCPPackets   OpenLive -> BPF "tcp and port 8001" -> packet loop
//	handlePacket        per-direction stream buffering + frame extraction
//	takeFrames          (decode.go) append to the stream, emit complete frames
//	decodeBody          (decode.go) zlib / plaintext / xor(0x98) decoding
//
// Frame layout lives in decode.go.

import (
	"encoding/hex"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

const (
	gamePort       = 8001
	bpfFilter      = "tcp and port 8001"
	frameHeaderLen = 13
	snapLen        = 65535 // 0xffff in the original
	maxFrameLen    = 1 << 20
	frameLogLimit  = 20
)

// payload kinds stored in buf[12]
const (
	dataTypePlain = 2
	dataTypeZlib  = 3
	dataTypeXor   = 5
)

var dataTypeName = map[int]string{
	dataTypePlain: "明文",
	dataTypeZlib:  "zlib",
	dataTypeXor:   "异或",
}

// frameLogCount limits how many frames are logged in detail.
var (
	frameLogCountMu int
)

func frameLogAllowed() bool {
	if frameLogCountMu >= frameLogLimit {
		return false
	}
	frameLogCountMu++
	return true
}

// runNpcap enumerates the capture devices and starts one capture goroutine per
// usable device.
func runNpcap() {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		log.Println("查找网卡失败:", err)
		return
	}
	if len(devices) == 0 {
		log.Println("未找到可用网卡")
		return
	}

	for i, d := range devices {
		fmt.Printf("%d: %s (%s)\n", i, d.Name, d.Description)
	}

	started := 0
	done := make(chan struct{})
	for _, d := range devices {
		if len(d.Addresses) == 0 {
			continue
		}
		started++
		name := d.Name
		go captureTCPPackets(name)
	}
	if started == 0 {
		log.Println("没有带地址的网卡, 无法抓包")
		return
	}
	<-done // block forever; capture goroutines own the lifetime
}

// captureTCPPackets opens one device and feeds every TCP packet to handlePacket.
func captureTCPPackets(device string) {
	handle, err := pcap.OpenLive(device, snapLen, true, 10*time.Millisecond)
	if err != nil {
		log.Printf("open device %s failed: %v\n", device, err)
		return
	}
	defer handle.Close()

	if err := handle.SetBPFFilter(bpfFilter); err != nil {
		log.Printf("set BPF filter on %s failed: %v\n", device, err)
		return
	}

	log.Printf("capturing TCP packets on %s, port %d...\n", device, gamePort)

	source := gopacket.NewPacketSource(handle, handle.LinkType())
	for packet := range source.Packets() {
		handlePacket(packet)
	}
}

// getTimestamp is the capture timestamp in milliseconds.
func getTimestamp() int64 { return time.Now().UnixMilli() }

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// handlePacket extracts the TCP payload and feeds the per-direction stream.
func handlePacket(packet gopacket.Packet) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("handlePacket panic recovered: %v", r)
		}
	}()

	tcpLayer := packet.Layer(layers.LayerTypeTCP)
	if tcpLayer == nil {
		return
	}
	tcp, _ := tcpLayer.(*layers.TCP)
	if tcp == nil {
		return
	}
	payload := tcp.Payload // gopacket v1.1.19 exposes the payload as a field
	if len(payload) == 0 {
		return
	}

	srcIP, dstIP := "", ""
	if n := packet.NetworkLayer(); n != nil {
		srcIP = n.NetworkFlow().Src().String()
		dstIP = n.NetworkFlow().Dst().String()
	}
	src := fmt.Sprintf("%s:%d", srcIP, tcp.SrcPort)
	dst := fmt.Sprintf("%s:%d", dstIP, tcp.DstPort)
	received := int(tcp.SrcPort) == gamePort

	// one buffer per direction, as in the original
	key := src + " -> " + dst
	for _, p := range takeFrames(key, payload) {
		// the original only parses a fixed set of command ids; anything else is
		// logged (at most 5 times per id) and dropped
		if !isKnownCommandID(p.cmdID) {
			logUnknownCommandPacket(p.cmdID, p.body)
			continue
		}
		handleExtracted(p, src, dst, received)
	}
}

// handleExtracted decodes one frame body and dispatches it by cmd id.
func handleExtracted(p extractedPacket, src, dst string, received bool) {
	if len(p.body) == 0 {
		return
	}

	dataType := int(p.body[0])
	text := decodeBody(p.body)

	if frameLogAllowed() {
		head := text
		if len(head) > 60 {
			head = head[:60]
		}
		raw := p.body
		if len(raw) > 24 {
			raw = raw[:24]
		}
		log.Printf("帧 cmd=%d 类型=%d(%s) len=%d head=%s 解码=%q",
			p.cmdID, dataType, dataTypeName[dataType], p.frameLen, hex.EncodeToString(raw), head)
	}

	ParseData(p.cmdID, p.body, text, src, dst)
}

// unknown-cmd logging is capped per command id, like the original
var (
	unknownCmdMu    sync.Mutex
	unknownCmdCount = map[int]int{}
)

func logUnknownCommandPacket(cmdID int, body []byte) {
	unknownCmdMu.Lock()
	unknownCmdCount[cmdID]++
	count := unknownCmdCount[cmdID]
	unknownCmdMu.Unlock()
	if count > 5 {
		return
	}
	log.Printf("[UNKNOWN-CMD] cmd=%d 第%d次 类型=%d 长度=%d", cmdID, count, int(body[0]), len(body))
}
