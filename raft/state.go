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
