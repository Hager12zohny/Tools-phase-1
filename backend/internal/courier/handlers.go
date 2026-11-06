package courier

import (
	"errors"
	"log"
	"net/http"

	"bostalite/internal/auth"
	"bostalite/internal/orders"
	"bostalite/internal/platform"
)

type handler struct {
	store store
}

func writeStoreError(w http.ResponseWriter, err error, action string) {
	switch {
	case errors.Is(err, orders.ErrNotFound):
		platform.WriteError(w, http.StatusNotFound, "order not found")
	case errors.Is(err, ErrWrongState), errors.Is(err, ErrOrderClosed):
		platform.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrUnknownCourier):
		platform.WriteValidation(w, map[string]string{"courier_id": "Choose an existing courier"})
	default:
		log.Printf("%s: %v", action, err)
		platform.WriteError(w, http.StatusInternalServerError, "could not "+action)
	}
}

func (h handler) respondWithOrder(w http.ResponseWriter, r *http.Request, id int64) {
	o, err := orders.ScanOrder(h.store.db.QueryRow(r.Context(), orders.SelectSQL+` WHERE o.id = $1`, id))
	if err != nil {
		writeStoreError(w, err, "load order")
		return
	}
	platform.WriteJSON(w, http.StatusOK, o)
}

func (h handler) mine(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.assignedTo(r.Context(), auth.Caller(r).UserID)
	if err != nil {
		writeStoreError(w, err, "load orders")
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h handler) accept(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	if err := h.store.accept(r.Context(), id, auth.Caller(r).UserID); err != nil {
		writeStoreError(w, err, "accept order")
		return
	}
	h.respondWithOrder(w, r, id)
}

func (h handler) decline(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	if err := h.store.decline(r.Context(), id, auth.Caller(r).UserID); err != nil {
		writeStoreError(w, err, "decline order")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, ok := previousStatus[in.Status]; !ok {
		platform.WriteValidation(w, map[string]string{"status": "Status must be picked_up, in_transit or delivered"})
		return
	}
	if err := h.store.advance(r.Context(), id, auth.Caller(r).UserID, in.Status); err != nil {
		writeStoreError(w, err, "update order")
		return
	}
	h.respondWithOrder(w, r, id)
}

func (h handler) assignments(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.activeOrders(r.Context())
	if err != nil {
		writeStoreError(w, err, "load assignments")
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h handler) reassign(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	var in struct {
		CourierID int64 `json:"courier_id"`
	}
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.CourierID <= 0 {
		platform.WriteValidation(w, map[string]string{"courier_id": "Choose a courier"})
		return
	}
	if err := h.store.reassign(r.Context(), id, in.CourierID, auth.Caller(r).UserID); err != nil {
		writeStoreError(w, err, "reassign order")
		return
	}
	h.respondWithOrder(w, r, id)
}
