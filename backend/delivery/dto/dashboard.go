package dto

import "ticketing/domain"

type PayoutCountsResponse struct {
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
}

type OrganizerDashboardResponse struct {
	TotalEvents int                  `json:"total_events"`
	TicketsSold int                  `json:"tickets_sold"`
	Finance     BalanceResponse      `json:"finance"`
	Payouts     PayoutCountsResponse `json:"payouts"`
}

type AdminDashboardResponse struct {
	TotalOrganizers int                  `json:"total_organizers"`
	TotalEvents     int                  `json:"total_events"`
	TicketsSold     int                  `json:"tickets_sold"`
	Finance         BalanceResponse      `json:"finance"`
	Payouts         PayoutCountsResponse `json:"payouts"`
}

type AttendeeDashboardResponse struct {
	Bookings int `json:"bookings"`
	Tickets  int `json:"tickets"`
}

type POSDashboardResponse struct {
	Sales       int   `json:"sales"`
	TicketsSold int   `json:"tickets_sold"`
	CashCents   int64 `json:"cash_cents"`
}

type ScannerDashboardResponse struct {
	AssignedEvents int `json:"assigned_events"`
	CheckIns       int `json:"check_ins"`
}

type DashboardResponse struct {
	Role      string                      `json:"role"`
	Organizer *OrganizerDashboardResponse `json:"organizer,omitempty"`
	Admin     *AdminDashboardResponse     `json:"admin,omitempty"`
	Attendee  *AttendeeDashboardResponse  `json:"attendee,omitempty"`
	POS       *POSDashboardResponse       `json:"pos,omitempty"`
	Scanner   *ScannerDashboardResponse   `json:"scanner,omitempty"`
}

func newPayoutCounts(c domain.PayoutCounts) PayoutCountsResponse {
	return PayoutCountsResponse{Pending: c.Pending, Approved: c.Approved, Rejected: c.Rejected}
}

func NewDashboardResponse(d *domain.Dashboard) DashboardResponse {
	res := DashboardResponse{Role: string(d.Role)}
	if o := d.Organizer; o != nil {
		res.Organizer = &OrganizerDashboardResponse{
			TotalEvents: o.Totals.Events, TicketsSold: o.Totals.TicketsSold,
			Finance: NewBalanceResponse(o.Finance), Payouts: newPayoutCounts(o.Payouts),
		}
	}
	if a := d.Admin; a != nil {
		res.Admin = &AdminDashboardResponse{
			TotalOrganizers: a.Organizers, TotalEvents: a.Totals.Events, TicketsSold: a.Totals.TicketsSold,
			Finance: NewBalanceResponse(a.Finance), Payouts: newPayoutCounts(a.Payouts),
		}
	}
	if a := d.Attendee; a != nil {
		res.Attendee = &AttendeeDashboardResponse{Bookings: a.Bookings, Tickets: a.Tickets}
	}
	if p := d.POS; p != nil {
		res.POS = &POSDashboardResponse{Sales: p.Sales, TicketsSold: p.TicketsSold, CashCents: p.CashCents}
	}
	if s := d.Scanner; s != nil {
		res.Scanner = &ScannerDashboardResponse{AssignedEvents: s.AssignedEvents, CheckIns: s.CheckIns}
	}
	return res
}
