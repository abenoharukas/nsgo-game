package gamedebug

import (
	"bytes"
	"testing"
)

func TestProfileHeap(t *testing.T) {
	b, e := ProfileHeap()
	if e != nil || len(b) == 0 {
		t.Fatalf("profile %d %v", len(b), e)
	}
}

func TestWriteHeapProfile(t *testing.T) {
	var b bytes.Buffer
	if err := WriteHeapProfile(&b); err != nil || b.Len() == 0 {
		t.Fatalf("WriteHeapProfile wrote %d bytes, error %v", b.Len(), err)
	}
}

func TestStartCPUProfileRefusesConcurrentProfile(t *testing.T) {
	var first, second bytes.Buffer
	if err := StartCPUProfile(&first); err != nil {
		t.Fatalf("StartCPUProfile: %v", err)
	}
	err := StartCPUProfile(&second)
	StopCPUProfile()
	if err == nil {
		t.Fatal("second StartCPUProfile succeeded, want an error while a profile runs")
	}
	if first.Len() == 0 {
		t.Fatal("StopCPUProfile flushed no profile data")
	}
}
