package validate

import (
	"testing"

	"warehouse/internal/model"
)

func TestItem(t *testing.T) {
	if errs := Item(model.ItemInput{SKU: "S1", Name: "N", Category: "C", Unit: "U"}); len(errs) != 0 {
		t.Fatalf("valid item rejected: %v", errs)
	}
	if errs := Item(model.ItemInput{MinStock: -1}); len(errs) == 0 {
		t.Fatal("empty required fields + negative min_stock should fail")
	}
}

func TestReceive(t *testing.T) {
	if errs := Receive(model.ReceiveInput{ItemID: "i", LocationID: "l", Qty: 5}); len(errs) != 0 {
		t.Fatalf("valid receive rejected: %v", errs)
	}
	// qty must be > 0 (no negative/zero stock intake)
	if errs := Receive(model.ReceiveInput{ItemID: "i", LocationID: "l", Qty: 0}); len(errs) == 0 {
		t.Fatal("qty=0 should fail")
	}
	if errs := Receive(model.ReceiveInput{ItemID: "i", LocationID: "l", Qty: -3}); len(errs) == 0 {
		t.Fatal("negative qty should fail")
	}
}

func TestTransfer(t *testing.T) {
	ok := model.TransferInput{ItemID: "i", FromLocationID: "a", ToLocationID: "b", Qty: 2}
	if errs := Transfer(ok); len(errs) != 0 {
		t.Fatalf("valid transfer rejected: %v", errs)
	}
	same := model.TransferInput{ItemID: "i", FromLocationID: "a", ToLocationID: "a", Qty: 2}
	if errs := Transfer(same); len(errs) == 0 {
		t.Fatal("same source/dest should fail")
	}
}

func TestAdjust(t *testing.T) {
	if errs := Adjust(model.AdjustInput{ItemID: "i", LocationID: "l", NewQty: 0}); len(errs) != 0 {
		t.Fatalf("new_qty=0 should be valid: %v", errs)
	}
	// negative absolute quantity is rejected -> stock can't go negative
	if errs := Adjust(model.AdjustInput{ItemID: "i", LocationID: "l", NewQty: -1}); len(errs) == 0 {
		t.Fatal("negative new_qty should fail")
	}
}
