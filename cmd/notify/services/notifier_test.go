package services

import (
	"strings"
	"testing"

	"Notifier/models"
)

type mockFetcher struct {
	products []models.Product
	err      error
}

func (m *mockFetcher) FetchProducts() ([]models.Product, error) {
	return m.products, m.err
}

type mockStore struct {
	needsFn       func(int64) (bool, error)
	existsFn      func(int64) (bool, error)
	insertFn      func(int64, string, string, string) error
	hasChangedFn  func(int64, string, string) (bool, error)
	updateDataFn  func(int64, string, string) error
	markNotifiedFn func([]int64) error
	closeFn       func() error
}

func (m *mockStore) NeedsNotification(id int64) (bool, error)  { return m.needsFn(id) }
func (m *mockStore) Exists(id int64) (bool, error)             { return m.existsFn(id) }
func (m *mockStore) Insert(id int64, t, d, p string) error     { return m.insertFn(id, t, d, p) }
func (m *mockStore) HasChanged(id int64, d, p string) (bool, error) { return m.hasChangedFn(id, d, p) }
func (m *mockStore) UpdateData(id int64, d, p string) error    { return m.updateDataFn(id, d, p) }
func (m *mockStore) MarkNotified(ids []int64) error            { return m.markNotifiedFn(ids) }
func (m *mockStore) Close() error                              { return m.closeFn() }

type mockSender struct {
	sendFn func(to, subject, body string) error
}

func (m *mockSender) Send(to, subject, body string) error { return m.sendFn(to, subject, body) }

func TestNotifierService_NewProductTriggersNotification(t *testing.T) {
	var sentSubject, sentBody string

	svc := NewNotifierService(
		&mockFetcher{
			products: []models.Product{{ID: 1, Title: "New Car", Handle: "new-car"}},
		},
		&mockStore{
			needsFn:  func(id int64) (bool, error) { return true, nil },
			existsFn: func(id int64) (bool, error) { return false, nil },
			insertFn: func(id int64, t, d, p string) error { return nil },
			hasChangedFn: func(id int64, d, p string) (bool, error) { return true, nil },
			markNotifiedFn: func(ids []int64) error { return nil },
		},
		&mockSender{
			sendFn: func(to, subject, body string) error {
				sentSubject = subject
				sentBody = body
				return nil
			},
		},
		":memory:",
		"test@example.com",
	)

	if err := svc.Run(); err != nil {
		t.Fatal("Run() returned error:", err)
	}

	if sentSubject == "" {
		t.Fatal("expected email to be sent")
	}
	if !strings.Contains(sentSubject, "New Hot Wheels") {
		t.Errorf("subject = %q, want it to contain 'New Hot Wheels'", sentSubject)
	}
	if !strings.Contains(sentBody, "New Car") {
		t.Errorf("body should contain product title 'New Car'")
	}
}

func TestNotifierService_NoNewProducts(t *testing.T) {
	var sent bool

	svc := NewNotifierService(
		&mockFetcher{
			products: []models.Product{{ID: 2, Title: "Old Car"}},
		},
		&mockStore{
			needsFn:  func(id int64) (bool, error) { return false, nil },
			hasChangedFn: func(id int64, d, p string) (bool, error) { return false, nil },
		},
		&mockSender{
			sendFn: func(to, subject, body string) error {
				sent = true
				return nil
			},
		},
		":memory:",
		"test@example.com",
	)

	if err := svc.Run(); err != nil {
		t.Fatal("Run() returned error:", err)
	}

	if sent {
		t.Error("expected no email when no new products")
	}
}

func TestNotifierService_ChangedDataTriggersNotification(t *testing.T) {
	var sent bool

	svc := NewNotifierService(
		&mockFetcher{
			products: []models.Product{{
				ID: 3, Title: "Changed Car", Handle: "changed-car",
				Variants: []models.Variant{{Price: "34.99"}},
				BodyHTML: "Release Date: June 2026",
			}},
		},
		&mockStore{
			needsFn:  func(id int64) (bool, error) { return false, nil },
			hasChangedFn: func(id int64, d, p string) (bool, error) { return true, nil },
			updateDataFn: func(id int64, d, p string) error { return nil },
			markNotifiedFn: func(ids []int64) error { return nil },
		},
		&mockSender{
			sendFn: func(to, subject, body string) error {
				sent = true
				return nil
			},
		},
		":memory:",
		"test@example.com",
	)

	if err := svc.Run(); err != nil {
		t.Fatal("Run() returned error:", err)
	}

	if !sent {
		t.Error("expected email when product data changed")
	}
}

func TestNotifierService_FetchError(t *testing.T) {
	svc := NewNotifierService(
		&mockFetcher{err: assertError("network error")},
		&mockStore{},
		&mockSender{},
		":memory:",
		"test@example.com",
	)

	if err := svc.Run(); err == nil {
		t.Fatal("expected error from fetch, got nil")
	} else if !strings.Contains(err.Error(), "network error") {
		t.Errorf("error = %q, want it to contain 'network error'", err)
	}
}

type assertError string

func (e assertError) Error() string { return string(e) }

func TestNotifierService_ExistingPendingProductNotInsertedAgain(t *testing.T) {
	var inserted bool

	svc := NewNotifierService(
		&mockFetcher{
			products: []models.Product{{ID: 4, Title: "Pending Car"}},
		},
		&mockStore{
			needsFn:  func(id int64) (bool, error) { return true, nil },
			existsFn: func(id int64) (bool, error) { return true, nil },
			insertFn: func(id int64, t, d, p string) error {
				inserted = true
				return nil
			},
			markNotifiedFn: func(ids []int64) error { return nil },
		},
		&mockSender{
			sendFn: func(to, subject, body string) error { return nil },
		},
		":memory:",
		"test@example.com",
	)

	if err := svc.Run(); err != nil {
		t.Fatal("Run() returned error:", err)
	}

	if inserted {
		t.Error("should not insert again for existing pending product")
	}
}

func TestBuildEmailHTML(t *testing.T) {
	products := []models.Product{
		{
			ID:    1,
			Title: "Test Car",
			Handle: "test-car",
			Variants: []models.Variant{{Price: "29.99"}},
			Images: []models.Image{{Src: "https://example.com/img.jpg"}},
			BodyHTML: "Release Date: December 15, 2025",
		},
		{
			ID:    2,
			Title: "Another Car",
			Handle: "another-car",
			Variants: []models.Variant{{Price: "34.99"}},
		},
	}

	html := BuildEmailHTML(products)

	checks := []string{
		"New RLC Drops Detected",
		"Test Car",
		"Another Car",
		"$29.99",
		"$34.99",
		"December 15, 2025",
		"https://example.com/img.jpg",
		"View on Mattel Creations",
		"Browse all RLC cars",
	}

	for _, c := range checks {
		if !strings.Contains(html, c) {
			t.Errorf("HTML should contain %q", c)
		}
	}
}

func TestBuildEmailHTML_NoProducts(t *testing.T) {
	html := BuildEmailHTML(nil)
	if !strings.Contains(html, "New RLC Drop Detected") {
		t.Errorf("singular 'Drop' expected for 0 products, got: %s", html[:100])
	}
}

func TestBuildEmailHTML_SingleProduct(t *testing.T) {
	html := BuildEmailHTML([]models.Product{{ID: 1, Title: "Solo Car"}})
	if !strings.Contains(html, "New RLC Drop Detected") {
		t.Errorf("singular 'Drop' expected for 1 product")
	}
	if strings.Contains(html, "Drops") {
		t.Errorf("should not use plural 'Drops' for single product")
	}
}

func TestBuildEmailHTML_EscapesHTML(t *testing.T) {
	html := BuildEmailHTML([]models.Product{{
		ID:    1,
		Title: "<script>alert('xss')</script>",
	}})
	if strings.Contains(html, "<script>") {
		t.Error("should escape HTML chars in title")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Error("should use escaped entities for <script>")
	}
}

func TestPlural(t *testing.T) {
	if plural(0) != "" {
		t.Error("plural(0) should be empty")
	}
	if plural(1) != "" {
		t.Error("plural(1) should be empty")
	}
	if plural(2) != "s" {
		t.Error("plural(2) should be 's'")
	}
}
