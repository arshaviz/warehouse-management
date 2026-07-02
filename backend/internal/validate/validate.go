// Package validate holds pure input validators used by handlers before hitting services.
// Pure functions = trivially unit-testable (see validate_test.go).
package validate

import (
	"strings"

	"warehouse/internal/model"
	"warehouse/internal/response"
)

type errs = []response.FieldError

func req(field, val string, e *errs) {
	if strings.TrimSpace(val) == "" {
		*e = append(*e, response.FieldError{Field: field, Reason: "required"})
	}
}

func Item(in model.ItemInput) errs {
	var e errs
	req("sku", in.SKU, &e)
	req("name", in.Name, &e)
	req("category", in.Category, &e)
	req("unit", in.Unit, &e)
	if in.MinStock < 0 {
		e = append(e, response.FieldError{Field: "min_stock", Reason: "must be >= 0"})
	}
	return e
}

func Location(in model.LocationInput) errs {
	var e errs
	req("code", in.Code, &e)
	req("zone", in.Zone, &e)
	req("type", in.Type, &e)
	return e
}

func Receive(in model.ReceiveInput) errs {
	var e errs
	req("item_id", in.ItemID, &e)
	req("location_id", in.LocationID, &e)
	if in.Qty <= 0 {
		e = append(e, response.FieldError{Field: "qty", Reason: "must be > 0"})
	}
	return e
}

func Transfer(in model.TransferInput) errs {
	var e errs
	req("item_id", in.ItemID, &e)
	req("from_location_id", in.FromLocationID, &e)
	req("to_location_id", in.ToLocationID, &e)
	if in.Qty <= 0 {
		e = append(e, response.FieldError{Field: "qty", Reason: "must be > 0"})
	}
	if in.FromLocationID != "" && in.FromLocationID == in.ToLocationID {
		e = append(e, response.FieldError{Field: "to_location_id", Reason: "must differ from source"})
	}
	return e
}

func Adjust(in model.AdjustInput) errs {
	var e errs
	req("item_id", in.ItemID, &e)
	req("location_id", in.LocationID, &e)
	if in.NewQty < 0 {
		e = append(e, response.FieldError{Field: "new_qty", Reason: "must be >= 0"})
	}
	return e
}

func Warehouse(in model.WarehouseInput) errs {
	var e errs
	req("code", in.Code, &e)
	req("name", in.Name, &e)
	req("city", in.City, &e)
	return e
}

func Issue(in model.IssueInput) errs {
	var e errs
	req("item_id", in.ItemID, &e)
	req("location_id", in.LocationID, &e)
	if in.Qty <= 0 {
		e = append(e, response.FieldError{Field: "qty", Reason: "must be > 0"})
	}
	return e
}

func Request(in model.RequestInput) errs {
	var e errs
	switch in.Type {
	case "INBOUND", "OUTBOUND":
		req("item_id", in.ItemID, &e)
		req("location_id", in.LocationID, &e)
		if in.Qty <= 0 {
			e = append(e, response.FieldError{Field: "qty", Reason: "must be > 0"})
		}
	case "NEW_ITEM":
		req("sku", in.SKU, &e)
		req("item_name", in.ItemName, &e)
		req("category", in.Category, &e)
		req("unit", in.Unit, &e)
	default:
		e = append(e, response.FieldError{Field: "type", Reason: "must be INBOUND, OUTBOUND, or NEW_ITEM"})
	}
	return e
}

func Login(in model.LoginInput) errs {
	var e errs
	req("username", in.Username, &e)
	req("password", in.Password, &e)
	return e
}
