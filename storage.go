package main

import (
	"sync"
)

type Storage struct {
	Cards        map[string]*Card
	Transactions map[string][]*Transaction
	mu           sync.RWMutex
}

var store = Storage{
	Cards:        make(map[string]*Card),
	Transactions: make(map[string][]*Transaction),
}
