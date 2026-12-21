// Package raft is customary. Every file declares the package it belongs to.
package raft

type leader struct {
	nextIndex  []int
	matchIndex []int
}

type command struct {
	operation string
	key       string
	value     int
}

type entry struct {
	term    int
	command command
}

type server struct {
	status      string
	votedFor    int // 0 is the default "I have not voted for anybody"
	id          int // id should be minimum 1 since 0 means something in votedFor
	currentTerm int
	log         []entry
	leaderProp  leader
	commitIndex int
	lastApplied int
}
