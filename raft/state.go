package raft

type leader struct {
	nextIndex  []int
	matchIndex []int
}
