package models

import (
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // Asia/Jakarta must resolve even on hosts without zone files.

	"go.laravel.com/date"
	"go.laravel.com/model"
)

const SourceSalesProposal = "SALES_PROPOSAL"

// AdminQueue hides sales proposals from the Admin e-procurement queue.
func AdminQueue(q *model.Builder[EprocRequest]) *model.Builder[EprocRequest] {
	return q.WhereRaw("source IS DISTINCT FROM ?", SourceSalesProposal)
}

type EprocStatus string

const (
	EprocMasuk    EprocStatus = "Masuk"
	EprocDrafting EprocStatus = "Drafting"
	EprocHold     EprocStatus = "Hold"
	EprocDone     EprocStatus = "Done"
	EprocCancel   EprocStatus = "Cancel"
)

var eprocTransitions = map[EprocStatus][]EprocStatus{
	EprocMasuk:    {EprocDrafting, EprocCancel},
	EprocDrafting: {EprocDrafting, EprocHold, EprocDone, EprocCancel},
	EprocHold:     {EprocDrafting, EprocDone, EprocCancel},
}

// CurrentEprocStatus reads a stored status, including empty and legacy values.
func CurrentEprocStatus(stored *string) EprocStatus {
	switch {
	case stored == nil || *stored == "":
		return EprocMasuk
	case *stored == "Proses":
		return EprocDrafting
	default:
		return EprocStatus(*stored)
	}
}

func (s EprocStatus) CanBecome(next EprocStatus) bool {
	return slices.Contains(eprocTransitions[s], next)
}

// Released reports whether the SPH has its leader approval. It is not a contract.
func (q Quotation) Released() bool {
	return q.LeaderApprovedAt != nil
}

// SalesCompany returns the company of a sales SPH, stored as "sales:<company>".
func (q Quotation) SalesCompany() (string, bool) {
	return strings.CutPrefix(q.Company, "sales:")
}

type ContractValidity string

const (
	ContractActive   ContractValidity = "Aktif"
	ContractExpiring ContractValidity = "Segera Berakhir"
	ContractExpired  ContractValidity = "Kedaluwarsa"
)

var jakarta = func() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}

	return location
}()

// Validity is computed for the calendar day in Jakarta at the given moment.
func (c Contract) Validity(now time.Time) ContractValidity {
	if c.EndDate == nil {
		return ContractActive
	}

	today := date.Of(now.In(jakarta))
	switch {
	case c.EndDate.Before(today):
		return ContractExpired
	case c.EndDate.After(today.AddDays(7)):
		return ContractActive
	default:
		return ContractExpiring
	}
}

// CanProposeProcurement covers special prices and purchase requisitions.
func (u User) CanProposeProcurement() bool {
	return u.Role == RoleSuperadmin || u.Role == RoleAdminProcurement
}

func (u User) CanDecideProcurement() bool {
	return u.Role == RoleSuperadmin || u.Role == RoleLeaderSpecialist
}

// DisplayName describes an item that has no name of its own.
func (i EprocItem) DisplayName() string {
	var parts []string
	for _, part := range []*string{i.SubCategory, i.Brand} {
		if part != nil && *part != "" {
			parts = append(parts, *part)
		}
	}
	if len(parts) == 0 && i.Category != nil {
		return *i.Category
	}

	return strings.Join(parts, " ")
}
