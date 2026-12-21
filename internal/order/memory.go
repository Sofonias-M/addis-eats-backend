package order

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Store interface {
	Create(o *Order) error
	ByID(id string) (Order, error)
	UpdateStatus(id string, newStatus Status) (Order, error)
	Page(filter Filter, page, limit int) ([]Order, int, error)
	AssignCourier(id, courierID string) (Order, error)
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewMemoryStore() Store {
	return &MemoryStore{
		orders: make(map[string]*Order),
	}
}

// newID generates cryptographically random hex IDs (`o-a1b2`).
// SECURITY NOTE: Avoid sequential integer IDs (1, 2, 3). Sequential IDs create
// Insecure Direct Object Reference (IDOR) vulnerabilities where attackers iterate through order IDs.
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("o-%s", hex.EncodeToString(b))
}

func (s *MemoryStore) Create(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	o.ID = newID()
	for {
		o.ID = newID()
		if _, exists := s.orders[o.ID]; !exists {
			break
		}
	}
	o.PlacedAt = time.Now().UTC()
	s.orders[o.ID] = o
	return nil
}

func (s *MemoryStore) ByID(id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return *o, nil
}

// UpdateStatus validates transitions and mutates order status atomically under a write-lock.
func (s *MemoryStore) UpdateStatus(id string, newStatus Status) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}

	// Verify workflow transition rules
	if !o.Status.CanTransitionTo(newStatus) {
		return Order{}, fmt.Errorf(
			"cannot transition from %s to %s: %w",
			o.Status,
			newStatus,
			ErrIllegalTransition,
		)
	}

	o.Status = newStatus
	return *o, nil
}

// Page filters stored orders based on JWT scope and returns the requested page slice.
func (s *MemoryStore) Page(f Filter, page, limit int) ([]Order, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []Order
	for _, o := range s.orders {
		if f.UserID != "" && o.UserID != f.UserID {
			continue
		}
		if f.CourierID != "" && o.CourierID != f.CourierID && o.CourierID != "" {
			continue
		}
		if f.Status != "" {
			status, err := ParseStatus(f.Status)
			if err != nil {
				return nil, 0, err
			}
			if o.Status != status {
				continue
			}
		}
		filtered = append(filtered, *o)
	}

	total := len(filtered)
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].PlacedAt.Equal(filtered[j].PlacedAt) {
			return filtered[i].ID < filtered[j].ID
		}
		return filtered[i].PlacedAt.Before(filtered[j].PlacedAt)
	})

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 1
	}
	start := (page - 1) * limit
	if start >= total {
		return []Order{}, total, nil
	}

	end := start + limit
	if end > total {
		end = total
	}

	return filtered[start:end], total, nil
}

func isValidTransition(from, to Status) bool {
	switch from {
	case StatusPlaced:
		return to == StatusPreparing || to == StatusCancelled
	case StatusPreparing:
		return to == StatusDispatched || to == StatusCancelled
	case StatusDispatched:
		return to == StatusDelivered
	default:
		return false
	}
}

func (s Status) CanTransitionTo(next Status) bool {
	if s == StatusDelivered || s == StatusCancelled {
		return false
	}

	if next == StatusCancelled {
		return true
	}

	return next == s+1
}

func (s *MemoryStore) AssignCourier(id, courierID string) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}

	if o.CourierID != "" {
		return *o, nil
	}

	o.CourierID = courierID
	return *o, nil
}

// package order

// import (
// 	"crypto/rand"
// 	"encoding/hex"
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Store interface {
// 	Create(o *Order) error
// 	ByID(id string) (Order, error)
// 	UpdateStatus(id string, newStatus Status) (Order, error)
// }

// type MemoryStore struct {
// 	mu     sync.RWMutex
// 	orders map[string]*Order
// }

// func NewMemoryStore() Store {
// 	return &MemoryStore{
// 		orders: make(map[string]*Order),
// 	}
// }

// // newID generates cryptographically random hex IDs (`o-a1b2`).
// // SECURITY NOTE: Avoid sequential integer IDs (1, 2, 3). Sequential IDs create
// // Insecure Direct Object Reference (IDOR) vulnerabilities where attackers iterate through order IDs.
// func newID() string {
// 	b := make([]byte, 2)
// 	_, _ = rand.Read(b)
// 	return fmt.Sprintf("o-%s", hex.EncodeToString(b))
// }

// func (s *MemoryStore) Create(o *Order) error {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	o.ID = newID()
// 	o.PlacedAt = time.Now().UTC()
// 	s.orders[o.ID] = o
// 	return nil
// }

// func (s *MemoryStore) ByID(id string) (Order, error) {
// 	s.mu.RLock()
// 	defer s.mu.RUnlock()

// 	o, ok := s.orders[id]
// 	if !ok {
// 		return Order{}, ErrNotFound
// 	}
// 	return *o, nil
// }

// // UpdateStatus validates transitions and mutates order status atomically under a write-lock.
// func (s *MemoryStore) UpdateStatus(id string, newStatus Status) (Order, error) {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	o, ok := s.orders[id]
// 	if !ok {
// 		return Order{}, ErrNotFound
// 	}

// 	// Verify workflow transition rules
// 	if !o.Status.CanTransitionTo(newStatus) {
// 		return Order{}, fmt.Errorf("cannot transition from %s to %s: %w", o.Status, newStatus, ErrIllegalTransition)
// 	}

// 	o.Status = newStatus
// 	return *o, nil
// }

// package order

// import (
// 	"crypto/rand"
// 	"encoding/hex"
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Store interface {
// 	Create(o *Order) error
// 	ByID(id string) (Order, error)
// 	UpdateStatus(id string, newStatus Status) (Order, error)
// }

// type MemoryStore struct {
// 	mu     sync.RWMutex
// 	orders map[string]*Order
// }

// func NewMemoryStore() Store {
// 	return &MemoryStore{
// 		orders: make(map[string]*Order),
// 	}
// }

// // newID generates cryptographically random hex IDs (`o-a1b2`).
// // SECURITY NOTE: Avoid sequential integer IDs (1, 2, 3). Sequential IDs create
// // Insecure Direct Object Reference (IDOR) vulnerabilities where attackers iterate through order IDs.
// func newID() string {
// 	b := make([]byte, 2)
// 	_, _ = rand.Read(b)
// 	return fmt.Sprintf("o-%s", hex.EncodeToString(b))
// }

// func (s *MemoryStore) Create(o *Order) error {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	o.ID = newID()
// 	o.PlacedAt = time.Now().UTC()
// 	s.orders[o.ID] = o
// 	return nil
// }

// func (s *MemoryStore) ByID(id string) (Order, error) {
// 	s.mu.RLock()
// 	defer s.mu.RUnlock()

// 	o, ok := s.orders[id]
// 	if !ok {
// 		return Order{}, ErrNotFound
// 	}
// 	return *o, nil
// }

// // UpdateStatus validates transitions and mutates order status atomically under a write-lock.
// func (s *MemoryStore) UpdateStatus(id string, newStatus Status) (Order, error) {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	o, ok := s.orders[id]
// 	if !ok {
// 		return Order{}, ErrNotFound
// 	}

// 	// Verify workflow transition rules
// 	if !o.Status.CanTransitionTo(newStatus) {
// 		return Order{}, fmt.Errorf("cannot transition from %s to %s: %w", o.Status, newStatus, ErrIllegalTransition)
// 	}

// 	o.Status = newStatus
// 	return *o, nil
// }

// package order

// import (
// 	"crypto/rand"
// 	"encoding/hex"
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Store interface {
// 	Create(o *Order) error
// }

// type MemoryStore struct {
// 	mu     sync.RWMutex
// 	orders map[string]*Order
// }

// func NewMemoryStore() Store {
// 	return &MemoryStore{
// 		orders: make(map[string]*Order),
// 	}
// }

// func newID() string {
// 	b := make([]byte, 2)
// 	_, _ = rand.Read(b)
// 	return fmt.Sprintf("o-%s", hex.EncodeToString(b))
// }

// func (s *MemoryStore) Create(o *Order) error {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	o.ID = newID()
// 	o.PlacedAt = time.Now().UTC()
// 	s.orders[o.ID] = o
// 	return nil
// }

// type ordermemoryStore struct {
// 	mu     sync.RWMutex
// 	orders []Order
// }

// // NewMemoryStore seeds the eight initial Addis Eats Orderes
// func OrderNewMemoryStore() *ordermemoryStore {
// 	return &ordermemoryStore{
// 		orders: []Order{
// 			{ID: "d1", Name: "Shiro Wot", PriceSantim: 12000, IsFasting: true, Note: "Classic chickpea stew"},
// 			{ID: "d2", Name: "Beef Tibs", PriceSantim: 25000, IsFasting: false, Note: "Sautéed beef with onions and peppers"},
// 			{ID: "d3", Name: "Beyaynetu", PriceSantim: 18000, IsFasting: true, Note: "Combination vegetarian platter"},
// 			{ID: "d4", Name: "Special Kitfo", PriceSantim: 32000, IsFasting: false, Note: "Minced beef with mitmita and niter kibbeh"},
// 			{ID: "d5", Name: "Doro Wot", PriceSantim: 35000, IsFasting: false, Note: "Traditional chicken stew with boiled egg"},
// 			{ID: "d6", Name: "Asa Tibs", PriceSantim: 22000, IsFasting: true, Note: "Fried fish cutlets"},
// 			{ID: "d7", Name: "Firfir", PriceSantim: 15000, IsFasting: true, Note: "Shredded injera in spiced sauce"},
// 			{ID: "d8", Name: "Gomen besiga", PriceSantim: 20000, IsFasting: false, Note: "Collard greens cooked with beef"},
// 		},
// 	}
// }

// func (s *ordermemoryStore) All() ([]Order, error) {
// 	s.mu.RLock()
// 	defer s.mu.RUnlock()

// 	// Return a copy to prevent concurrent mutation
// 	dst := make([]Order, len(s.orders))
// 	copy(dst, s.orders)
// 	return dst, nil
// }

// func (s *ordermemoryStore) ByID(id string) (Order, error) {
// 	s.mu.RLock()
// 	defer s.mu.RUnlock()

// 	for _, d := range s.orders {
// 		if d.ID == id {
// 			return d, nil
// 		}
// 	}
// 	return Order{}, ErrNotFound
// }
