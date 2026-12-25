package winproc

import "testing"

// TestUsableSize_HeaderOnly asserts that a size holding only the header,
// as for an empty command line, is accepted
func TestUsableSize_HeaderOnly(t *testing.T) {
	if !usableSize(commandLineHeaderSize) {
		if !usableSize(commandLineHeaderSize) {
			t.Errorf("usableSize(%d) = false, want true", commandLineHeaderSize)
		}
	}
}

// TestUsableSize_TooSmall asserts that a size that cannot hold the header is rejected
func TestUsableSize_TooSmall(t *testing.T) {
	for _, size := range []uint32{0, commandLineHeaderSize - 1} {
		if usableSize(size) {
			t.Errorf("usableSize(%d) = true, want false", size)
		}
	}
}

// TestUsableSize_Limit asserts that our size limit is accepted
// and one byte more is rejected
func TestUsableSize_Limit(t *testing.T) {
	if !usableSize(maxCommandLineSize) {
		t.Errorf("usableSize(%d) = false, want true", maxCommandLineSize)
	}
	if usableSize(maxCommandLineSize + 1) {
		t.Errorf("usableSize(%d) = true, want false", maxCommandLineSize+1)
	}
}
