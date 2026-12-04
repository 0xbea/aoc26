package main

import "testing"

func Test1(t *testing.T) {
	want := 1
	result, err := countSquares("testmaps/one")
	if result != want || err != nil {
		t.Error("failed")
	}
}

func Test2(t *testing.T) {
	want := 2
	result, err := countSquares("testmaps/two")
	if result != want || err != nil {
		t.Error("failed")
	}
}

func Test3(t *testing.T) {
	want := 5
	result, err := countSquares("testmaps/three")
	if result != want || err != nil {
		t.Error("failed")
	}
}

func Test4(t *testing.T) {
	want := 30
	result, err := countSquares("testmaps/four")
	if result != want || err != nil {
		t.Error("failed")
	}
}
