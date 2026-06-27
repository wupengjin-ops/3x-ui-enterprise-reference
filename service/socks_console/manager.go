// Package socks_console provides a small, self-contained SOCKS5 inventory,
// health checker and email-to-outbound mapping layer for the enterprise panel.
package socks_console

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Node is a SOCKS5 outbound endpoint shown in the panel.
type Node struct {
	Tag       string `json:"tag"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
	User      string `json:"user,omitempty"`
	Pass      string `json:"pass,omitempty"`
	Enabled   bool   `json:"enabled"`
	Alive     bool   `json:"alive"`
	LatencyMS int64  `json:"latency_ms"`
	FailCount int    `json:"fail_count"`
	LastCheck string `json:"last_check,omitempty"`
	LastOK    string `json:"last_ok,omitempty"`
}

// Mapping binds a client email to a SOCKS outbound tag.
type Mapping struct {
	Email       string `json:"email"`
	OutboundTag string `json:"outbound_tag"`
	Fallback    string `json:"fallback,omitempty"`
}

// Snapshot is returned to the dashboard.
type Snapshot struct {
	Nodes    []*Node    `json:"nodes"`
	Mappings []*Mapping `json:"mappings"`
	Summary  Summary    `json:"summary"`
}

type Summary struct {
	Total     int `json:"total"`
	Enabled   int `json:"enabled"`
	Online    int `json:"online"`
	Offline   int `json:"offline"`
	Mappings  int `json:"mappings"`
	BestDelay int `json:"best_delay"`
}

type storeFile struct {
	Nodes    []*Node    `json:"nodes"`
	Mappings []*Mapping `json:"mappings"`
}

var (
	mu       sync.RWMutex
	nodes    = map[string]*Node{}
	mappings = map[string]*Mapping{}
	tagRE    = regexp.MustCompile(`^[A-Za-z0-9_.:-]{2,96}$`)
	emailRE  = regexp.MustCompile(`^[A-Za-z0-9_.@:-]{2,128}$`)
)

func init() {
	_ = Load()
}

func configPath() string {
	if value := strings.TrimSpace(os.Getenv("XUI_SOCKS_CONSOLE_FILE")); value != "" {
		return value
	}
	if st, err := os.Stat("/etc/x-ui"); err == nil && st.IsDir() {
		return "/etc/x-ui/socks_console.json"
	}
	return "socks_console.json"
}

// Load reads stored nodes and mappings from disk. Missing config is OK.
func Load() error {
	path := configPath()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var file storeFile
	if err := json.Unmarshal(data, &file); err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()
	nodes = map[string]*Node{}
	mappings = map[string]*Mapping{}
	for _, n := range file.Nodes {
		if n == nil || !validTag(n.Tag) {
			continue
		}
		if n.Port <= 0 || n.Port > 65535 {
			continue
		}
		copyNode := *n
		nodes[copyNode.Tag] = &copyNode
	}
	for _, m := range file.Mappings {
		if m == nil || !validEmail(m.Email) || !validTag(m.OutboundTag) {
			continue
		}
		copyMap := *m
		mappings[copyMap.Email] = &copyMap
	}
	return nil
}

func saveLocked() error {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil && filepath.Dir(path) != "." {
		return err
	}
	file := storeFile{Nodes: listNodesLocked(), Mappings: listMappingsLocked()}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func validTag(tag string) bool { return tagRE.MatchString(strings.TrimSpace(tag)) }
func validEmail(email string) bool {
	return emailRE.MatchString(strings.TrimSpace(email))
}

// UpsertNode creates or updates a SOCKS node.
func UpsertNode(n Node) (*Node, error) {
	n.Tag = strings.TrimSpace(n.Tag)
	n.Address = strings.TrimSpace(n.Address)
	if !validTag(n.Tag) {
		return nil, fmt.Errorf("invalid tag")
	}
	if n.Address == "" {
		return nil, fmt.Errorf("address is required")
	}
	if n.Port <= 0 || n.Port > 65535 {
		return nil, fmt.Errorf("invalid port")
	}
	if !n.Enabled {
		n.Enabled = true
	}

	mu.Lock()
	defer mu.Unlock()
	copyNode := n
	if old := nodes[n.Tag]; old != nil {
		copyNode.Alive = old.Alive
		copyNode.LatencyMS = old.LatencyMS
		copyNode.FailCount = old.FailCount
		copyNode.LastCheck = old.LastCheck
		copyNode.LastOK = old.LastOK
	}
	nodes[n.Tag] = &copyNode
	return nodes[n.Tag], saveLocked()
}

func RemoveNode(tag string) error {
	tag = strings.TrimSpace(tag)
	mu.Lock()
	defer mu.Unlock()
	delete(nodes, tag)
	for email, m := range mappings {
		if m.OutboundTag == tag {
			delete(mappings, email)
		}
	}
	return saveLocked()
}

func SetMapping(m Mapping) (*Mapping, error) {
	m.Email = strings.TrimSpace(m.Email)
	m.OutboundTag = strings.TrimSpace(m.OutboundTag)
	m.Fallback = strings.TrimSpace(m.Fallback)
	if !validEmail(m.Email) {
		return nil, fmt.Errorf("invalid email")
	}
	if !validTag(m.OutboundTag) {
		return nil, fmt.Errorf("invalid outbound tag")
	}
	mu.Lock()
	defer mu.Unlock()
	if nodes[m.OutboundTag] == nil {
		return nil, fmt.Errorf("unknown outbound tag")
	}
	copyMap := m
	mappings[m.Email] = &copyMap
	return mappings[m.Email], saveLocked()
}

func RemoveMapping(email string) error {
	email = strings.TrimSpace(email)
	mu.Lock()
	defer mu.Unlock()
	delete(mappings, email)
	return saveLocked()
}

func SnapshotState() Snapshot {
	mu.RLock()
	defer mu.RUnlock()
	ns := listNodesLocked()
	ms := listMappingsLocked()
	s := Summary{Total: len(ns), Mappings: len(ms), BestDelay: -1}
	for _, n := range ns {
		if n.Enabled {
			s.Enabled++
		}
		if n.Alive {
			s.Online++
			if n.LatencyMS >= 0 && (s.BestDelay == -1 || int(n.LatencyMS) < s.BestDelay) {
				s.BestDelay = int(n.LatencyMS)
			}
		} else if n.Enabled {
			s.Offline++
		}
	}
	return Snapshot{Nodes: ns, Mappings: ms, Summary: s}
}

func listNodesLocked() []*Node {
	result := make([]*Node, 0, len(nodes))
	for _, n := range nodes {
		copyNode := *n
		result = append(result, &copyNode)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Tag < result[j].Tag })
	return result
}

func listMappingsLocked() []*Mapping {
	result := make([]*Mapping, 0, len(mappings))
	for _, m := range mappings {
		copyMap := *m
		result = append(result, &copyMap)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Email < result[j].Email })
	return result
}

// CheckAll refreshes node connectivity using a TCP dial.
func CheckAll() Snapshot {
	mu.Lock()
	defer mu.Unlock()
	for _, n := range nodes {
		checkNodeLocked(n)
	}
	_ = saveLocked()
	return Snapshot{Nodes: listNodesLocked(), Mappings: listMappingsLocked(), Summary: summaryLocked()}
}

func summaryLocked() Summary {
	ns := listNodesLocked()
	ms := listMappingsLocked()
	s := Summary{Total: len(ns), Mappings: len(ms), BestDelay: -1}
	for _, n := range ns {
		if n.Enabled {
			s.Enabled++
		}
		if n.Alive {
			s.Online++
			if n.LatencyMS >= 0 && (s.BestDelay == -1 || int(n.LatencyMS) < s.BestDelay) {
				s.BestDelay = int(n.LatencyMS)
			}
		} else if n.Enabled {
			s.Offline++
		}
	}
	return s
}

func checkNodeLocked(n *Node) {
	n.LastCheck = time.Now().Format(time.RFC3339)
	if !n.Enabled {
		n.Alive = false
		n.LatencyMS = -1
		return
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(n.Address, fmt.Sprintf("%d", n.Port)), 2500*time.Millisecond)
	if err != nil {
		n.Alive = false
		n.LatencyMS = -1
		n.FailCount++
		return
	}
	_ = conn.Close()
	n.Alive = true
	n.LatencyMS = time.Since(start).Milliseconds()
	n.LastOK = n.LastCheck
}

// ExportXraySnippet builds ready-to-copy outbound and routing snippets.
func ExportXraySnippet() map[string]any {
	snap := SnapshotState()
	outbounds := make([]map[string]any, 0, len(snap.Nodes))
	for _, n := range snap.Nodes {
		server := map[string]any{"address": n.Address, "port": n.Port}
		if n.User != "" || n.Pass != "" {
			server["users"] = []map[string]string{{"user": n.User, "pass": n.Pass}}
		}
		outbounds = append(outbounds, map[string]any{
			"tag":      n.Tag,
			"protocol": "socks",
			"settings": map[string]any{"servers": []map[string]any{server}},
		})
	}
	rules := make([]map[string]any, 0, len(snap.Mappings))
	for _, m := range snap.Mappings {
		rules = append(rules, map[string]any{
			"type":        "field",
			"email":       []string{m.Email},
			"outboundTag": m.OutboundTag,
		})
	}
	return map[string]any{"outbounds": outbounds, "routing_rules": rules}
}
