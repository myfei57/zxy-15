package draft

import (
	"fmt"
	"strconv"

	"confighub/internal/item"
)

// Validator checks a draft against the item state.
type Validator struct {
	store *item.Store
}

// NewValidator creates a validator bound to an item store.
func NewValidator(store *item.Store) *Validator {
	return &Validator{store: store}
}

// Validate evaluates a draft against the constraint's current state.
func (v *Validator) Validate(d *Draft) error {
	// Read the constraint live from the store rather than the value copied when
	// the draft was created, so a constraint tightened while the draft was open
	// is enforced against its new value instead of the stale snapshot.
	constraint, ok := v.store.Get(d.ConstraintKey)
	if !ok {
		return fmt.Errorf("draft: constraint %s not configured for %s", d.ConstraintKey, d.Key)
	}
	maxLen, err := strconv.Atoi(constraint)
	if err != nil {
		return fmt.Errorf("draft: invalid constraint %q for %s", constraint, d.Key)
	}
	if len(d.Value) > maxLen {
		return fmt.Errorf("draft: value length %d exceeds constraint %d for %s", len(d.Value), maxLen, d.Key)
	}
	return nil
}
