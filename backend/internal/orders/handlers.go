package orders

import (
	"errors"
	"log"
	"net/http"
	"time"

	"bostalite/internal/auth"
	"bostalite/internal/platform"
)

type handler struct {
	store store
}

type courierInfo struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type orderDetails struct {
	Order
	Courier *courierInfo   `json:"courier"`
	History []HistoryEntry `json:"history"`
}

func writeStoreError(w http.ResponseWriter, err error, action string) {
	switch {
	case errors.Is(err, ErrNotFound):
		platform.WriteError(w, http.StatusNotFound, "order not found")
	case errors.Is(err, ErrNotCancellable), errors.Is(err, ErrNeedsCourier):
		platform.WriteError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("%s: %v", action, err)
		platform.WriteError(w, http.StatusInternalServerError, "could not "+action)
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	var in createInput
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.normalize()
	if errs := in.validate(time.Now().In(cairo)); len(errs) > 0 {
		platform.WriteValidation(w, errs)
		return
	}
	o, err := h.store.create(r.Context(), auth.Caller(r).UserID, in)
	if err != nil {
		writeStoreError(w, err, "create order")
		return
	}
	platform.WriteJSON(w, http.StatusCreated, o)
}

func (h handler) mine(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.byUser(r.Context(), auth.Caller(r).UserID)
	if err != nil {
		writeStoreError(w, err, "load orders")
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h handler) details(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	o, err := h.store.byID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err, "load order")
		return
	}
	c := auth.Caller(r)
	isCourier := o.CourierID != nil && *o.CourierID == c.UserID
	if c.Role != auth.RoleAdmin && o.UserID != c.UserID && !isCourier {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	hist, err := h.store.history(r.Context(), id)
	if err != nil {
		writeStoreError(w, err, "load order")
		return
	}
	d := orderDetails{Order: o, History: hist}
	if o.CourierID != nil {
		d.Courier = &courierInfo{ID: *o.CourierID, Name: *o.CourierName, Phone: *o.CourierPhone}
	}
	platform.WriteJSON(w, http.StatusOK, d)
}

func (h handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	if err := h.store.cancel(r.Context(), id, auth.Caller(r).UserID); err != nil {
		writeStoreError(w, err, "cancel order")
		return
	}
	o, err := h.store.byID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err, "load order")
		return
	}
	platform.WriteJSON(w, http.StatusOK, o)
}

func (h handler) adminList(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && !ValidStatus(status) {
		platform.WriteValidation(w, map[string]string{"status": "Unknown status"})
		return
	}
	list, err := h.store.all(r.Context(), status)
	if err != nil {
		writeStoreError(w, err, "load orders")
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h handler) adminSetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	var in statusInput
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ValidStatus(in.Status) {
		platform.WriteValidation(w, map[string]string{"status": "Unknown status"})
		return
	}
	if err := h.store.setStatus(r.Context(), id, in.Status, auth.Caller(r).UserID); err != nil {
		writeStoreError(w, err, "update order")
		return
	}
	o, err := h.store.byID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err, "load order")
		return
	}
	platform.WriteJSON(w, http.StatusOK, o)
}

func (h handler) adminDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := platform.PathID(r)
	if !ok {
		platform.WriteError(w, http.StatusNotFound, "order not found")
		return
	}
	if err := h.store.delete(r.Context(), id); err != nil {
		writeStoreError(w, err, "delete order")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
