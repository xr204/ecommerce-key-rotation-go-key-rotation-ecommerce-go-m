package main

import (
	"errors"
	"fmt"
)

type Order struct {
	ID         string
	TotalCents int
	Customer   string
}
type Plan struct{ Checkout, Fulfillment, Receipt, CustomerUpdate bool }

func planOrder(o Order) (Plan, error) {
	if o.ID == "" || o.TotalCents <= 0 || o.Customer == "" {
		return Plan{}, fmt.Errorf("order requires id, positive total, and customer")
	}
	return Plan{Checkout: true, Fulfillment: true, Receipt: true, CustomerUpdate: true}, nil
}

func rotateTemporaryKey(c *Client, project string) (result error) {
	// account.keys.rotate uses a grace window so checkout keeps serving during cutover.
	var created struct {
		ID  string `json:"key_id"`
		Key string `json:"key_secret"`
	}
	if err := c.Do("POST", "/v1/account/keys/create", map[string]any{"project_id": project, "name": "checkout-rotation-test", "scopes": []string{"logs.search"}, "idempotency_key": "checkout-rotation-2026"}, &created); err != nil {
		return err
	}
	if created.ID == "" {
		return fmt.Errorf("created key response has no id; cannot rotate or revoke")
	}
	defer func() {
		if err := c.Do("DELETE", "/v1/account/keys/revoke/"+created.ID, nil, nil); err != nil {
			result = errors.Join(result, fmt.Errorf("revoke temporary key %s: %w", created.ID, err))
		}
	}()
	if created.Key != "" {
		fmt.Println("Temporary key returned once; store it now because it cannot be retrieved again.")
	}
	var rotated struct {
		ID string `json:"key_id"`
	}
	if err := c.Do("POST", "/v1/account/keys/rotate/"+created.ID, map[string]any{"grace_hours": 24, "idempotency_key": "checkout-rotate-2026"}, &rotated); err != nil {
		return err
	}
	if rotated.ID == "" {
		return fmt.Errorf("rotated key response has no key_id; cannot revoke rotated key")
	}
	if rotated.ID != created.ID {
		if err := c.Do("DELETE", "/v1/account/keys/revoke/"+rotated.ID, nil, nil); err != nil {
			return fmt.Errorf("revoke rotated key %s: %w", rotated.ID, err)
		}
	}
	return nil
}
