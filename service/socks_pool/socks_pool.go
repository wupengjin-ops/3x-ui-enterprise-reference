package socks_pool

import (
	"fmt"
	"net"
	"sync"
	"time"
)

type Node struct {
	Tag   string
	Host  string
	Port  int
	Alive bool
	Fail  int
}

var pool = struct {
	mu sync.RWMutex
	m  map[string]*Node
}{m: make(map[string]*Node)}

func Add(n *Node) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.m[n.Tag] = n
}

func Get(tag string) *Node {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.m[tag]
}

func Check(n *Node) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", n.Host, n.Port), 2*time.Second)
	if err != nil {
		n.Alive = false
		n.Fail++
		return false
	}
	conn.Close()
	n.Alive = true
	return true
}
