package leetcode

import "strings"

// LeetCode #1166 - Design File System
//
// Each path segment is a node, a create needs an existing parent, and a get walks the stored segments.
type pathNode struct {
	children map[string]*pathNode
	value    int
}

type PathFileSystem struct {
	root *pathNode
}

func NewPathFileSystem() *PathFileSystem {
	return &PathFileSystem{root: &pathNode{children: map[string]*pathNode{}, value: -1}}
}

func (fs *PathFileSystem) CreatePath(path string, value int) bool {
	parts := strings.Split(path, "/")
	node := fs.root
	for i := 1; i < len(parts)-1; i++ {
		child, ok := node.children[parts[i]]
		if !ok {
			return false
		}
		node = child
	}
	name := parts[len(parts)-1]
	if _, ok := node.children[name]; ok {
		return false
	}
	node.children[name] = &pathNode{children: map[string]*pathNode{}, value: value}
	return true
}

func (fs *PathFileSystem) Get(path string) int {
	parts := strings.Split(path, "/")
	node := fs.root
	for i := 1; i < len(parts); i++ {
		child, ok := node.children[parts[i]]
		if !ok {
			return -1
		}
		node = child
	}
	return node.value
}
