package sourcing

import "testing"

func TestValidateSeekBatch(t *testing.T) {
	items, err := ValidateSeekBatch([]SeekItemInput{
		{Query: "  Curtain Rod  ", IsBulk: false, BulkQty: 0},
		{Query: "Luggage Bag", IsBulk: true, BulkQty: 50},
		{Query: "   ", IsBulk: false},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 valid items, got %d", len(items))
	}
	if items[0].Query != "Curtain Rod" || items[0].IsBulk {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].Query != "Luggage Bag" || !items[1].IsBulk || items[1].BulkQty != 50 {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}

	if _, err := ValidateSeekBatch(nil); err == nil {
		t.Fatalf("expected error for empty batch")
	}
	tooMany := make([]SeekItemInput, 21)
	for i := range tooMany {
		tooMany[i] = SeekItemInput{Query: "Item"}
	}
	if _, err := ValidateSeekBatch(tooMany); err == nil {
		t.Fatalf("expected error for > 20 items")
	}
}

func TestNextSeekStatus(t *testing.T) {
	if got := NextSeekStatus(3, 1, 24); got != "matched" {
		t.Fatalf("got %q, want matched", got)
	}
	if got := NextSeekStatus(0, 1, 24); got != "seeking" {
		t.Fatalf("got %q, want seeking", got)
	}
	if got := NextSeekStatus(0, 24, 24); got != "expired" {
		t.Fatalf("got %q, want expired", got)
	}
}
