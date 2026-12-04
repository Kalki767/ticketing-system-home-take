package main

import (
	"net/http"
	"time"
)

type eventSpec struct {
	title, category, venue string
	startsIn               time.Duration
	publish                bool
	tickets                []ticketSpec
}

type ticketSpec struct {
	name     string
	cents    int64
	quantity int
}

const day = 24 * time.Hour

var eventSpecs = []eventSpec{
	{"Addis Jazz Night", "concert", "Skylight Hall, Addis Ababa", 7 * day, true,
		[]ticketSpec{{"Regular", 2500, 200}, {"VIP", 7500, 40}, {"Early Bird", 1800, 50}}},
	{"Tech Summit 2027", "conference", "Millennium Hall, Addis Ababa", 14 * day, true,
		[]ticketSpec{{"Regular", 5000, 300}, {"Student", 2500, 100}}},
	{"Go Backend Workshop", "workshop", "Innovation Hub, Bole", 21 * day, true,
		[]ticketSpec{{"Standard", 1500, 30}}},
	{"City Marathon", "sports", "Meskel Square, Addis Ababa", 60 * day, false, nil},
}

func loadDemoData(a *api) {
	admin := a.login("admin@example.com")

	registerOrganizer(a, admin, "olive@example.com", "Olive Organizer", "Olive Events", true)
	registerOrganizer(a, admin, "pending@example.com", "Pat Pending", "Pending Promoters", false)
	owner := a.login("olive@example.com")

	events := map[string]string{}
	types := map[string]map[string]string{}
	for _, spec := range eventSpecs {
		id := createEvent(a, owner, spec)
		events[spec.title] = id
		types[spec.title] = createTicketTypes(a, owner, id, spec)
	}

	pos := createStaff(a, owner, "pos@example.com", "Peter POS", "pos")
	scanner := createStaff(a, owner, "scanner@example.com", "Sara Scanner", "scanner")
	jazz, summit := events["Addis Jazz Night"], events["Tech Summit 2027"]
	for _, staffID := range []string{pos, scanner} {
		assign(a, owner, staffID, jazz, summit)
	}

	ann := registerAttendee(a, "ann@example.com", "Ann Attendee")
	bob := registerAttendee(a, "bob@example.com", "Bob Buyer")
	annBooking := book(a, ann, jazz, map[string]int{types["Addis Jazz Night"]["Regular"]: 2, types["Addis Jazz Night"]["VIP"]: 1})
	pay(a, ann, annBooking, "success")
	failed := book(a, bob, summit, map[string]int{types["Tech Summit 2027"]["Regular"]: 1})
	pay(a, bob, failed, "failure")
	bobBooking := book(a, bob, summit, map[string]int{types["Tech Summit 2027"]["Regular"]: 2})
	pay(a, bob, bobBooking, "success")
	book(a, ann, events["Go Backend Workshop"], map[string]int{types["Go Backend Workshop"]["Standard"]: 1})

	posToken := a.login("pos@example.com")
	call[idBody](a, http.MethodPost, "/api/pos/sales/", posToken, map[string]any{
		"event_id": jazz, "customer_name": "Walk-in customer",
		"items": []map[string]any{{"ticket_type_id": types["Addis Jazz Night"]["Regular"], "quantity": 3}},
	})

	tickets := call[struct {
		Items []struct {
			Code string `json:"code"`
		} `json:"items"`
	}](a, http.MethodGet, "/api/tickets/?booking_id="+annBooking, ann, nil)
	if a.err == nil && len(tickets.Items) > 0 {
		call[idBody](a, http.MethodPost, "/api/tickets/validate/", a.login("scanner@example.com"),
			map[string]string{"code": tickets.Items[0].Code})
	}

	account := call[idBody](a, http.MethodPost, "/api/organizer/payout-accounts/", owner, map[string]string{
		"bank_name": "Commercial Bank", "account_name": "Olive Events", "account_number": "1000123456789",
	})
	paid := call[idBody](a, http.MethodPost, "/api/organizer/payouts/", owner,
		map[string]any{"payout_account_id": account.ID, "amount_cents": 10000})
	call[idBody](a, http.MethodPost, "/api/admin/payouts/"+paid.ID+"/approve/", admin, map[string]string{"notes": "Paid out"})
	call[idBody](a, http.MethodPost, "/api/organizer/payouts/", owner,
		map[string]any{"payout_account_id": account.ID, "amount_cents": 5000})
}

func registerOrganizer(a *api, admin, email, name, organization string, approve bool) string {
	created := call[idBody](a, http.MethodPost, "/api/auth/register-organizer/", "", map[string]string{
		"email": email, "password": demoPassword, "full_name": name, "organization_name": organization, "phone": "+251911000000",
	})
	if approve {
		call[idBody](a, http.MethodPost, "/api/admin/organizers/"+created.ID+"/approve/", admin, nil)
	}
	return created.ID
}

func registerAttendee(a *api, email, name string) string {
	return call[session](a, http.MethodPost, "/api/auth/register/", "", map[string]string{
		"email": email, "password": demoPassword, "full_name": name,
	}).Token
}

func createEvent(a *api, token string, spec eventSpec) string {
	start := time.Now().Add(spec.startsIn).UTC().Truncate(time.Hour)
	created := call[idBody](a, http.MethodPost, "/api/events/", token, map[string]any{
		"title": spec.title, "description": "Demo event: " + spec.title, "category": spec.category,
		"venue": spec.venue, "starts_at": start, "ends_at": start.Add(4 * time.Hour),
	})
	if spec.publish {
		call[idBody](a, http.MethodPost, "/api/events/"+created.ID+"/publish/", token, nil)
	}
	return created.ID
}

func createTicketTypes(a *api, token, eventID string, spec eventSpec) map[string]string {
	ids := map[string]string{}
	for _, t := range spec.tickets {
		created := call[idBody](a, http.MethodPost, "/api/events/"+eventID+"/ticket-types/", token, map[string]any{
			"name": t.name, "price_cents": t.cents, "total_quantity": t.quantity, "max_per_purchase": 6,
			"sale_starts_at": time.Now().Add(-day).UTC(), "sale_ends_at": time.Now().Add(spec.startsIn).UTC(),
		})
		ids[t.name] = created.ID
	}
	return ids
}

func createStaff(a *api, token, email, name, role string) string {
	return call[idBody](a, http.MethodPost, "/api/organizer/staff/", token, map[string]string{
		"email": email, "password": demoPassword, "full_name": name, "role": role,
	}).ID
}

func assign(a *api, token, staffID string, eventIDs ...string) {
	call[idBody](a, http.MethodPut, "/api/organizer/staff/"+staffID+"/events/", token, map[string]any{"event_ids": eventIDs})
}

func book(a *api, token, eventID string, quantities map[string]int) string {
	items := make([]map[string]any, 0, len(quantities))
	for typeID, quantity := range quantities {
		items = append(items, map[string]any{"ticket_type_id": typeID, "quantity": quantity})
	}
	return call[idBody](a, http.MethodPost, "/api/bookings/", token, map[string]any{"event_id": eventID, "items": items}).ID
}

func pay(a *api, token, bookingID, result string) {
	payment := call[idBody](a, http.MethodPost, "/api/bookings/"+bookingID+"/payments/", token, nil)
	call[idBody](a, http.MethodPost, "/api/payments/"+payment.ID+"/simulate/", token, map[string]string{"result": result})
}
