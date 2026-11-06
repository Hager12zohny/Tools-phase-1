package auth

import (
	"context"
	"errors"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"bostalite/internal/platform"
)

type handler struct {
	store  store
	secret string
}

type authResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

func (h handler) issue(w http.ResponseWriter, status int, u User) {
	token, err := platform.SignToken(h.secret, platform.Claims{UserID: u.ID, Role: u.Role})
	if err != nil {
		log.Printf("sign token: %v", err)
		platform.WriteError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	platform.WriteJSON(w, status, authResponse{Token: token, User: u})
}

func (h handler) register(w http.ResponseWriter, r *http.Request) {
	var in registerInput
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.normalize()
	if errs := in.validate(); len(errs) > 0 {
		platform.WriteValidation(w, errs)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	u, err := h.store.create(r.Context(), User{
		Name: in.Name, Email: in.Email, Phone: in.Phone, Role: in.Role, PasswordHash: string(hash),
	})
	if errors.Is(err, ErrEmailTaken) {
		platform.WriteJSON(w, http.StatusConflict, platform.ErrorBody{
			Error: "email already registered", Fields: map[string]string{"email": "This email is already registered"},
		})
		return
	}
	if err != nil {
		log.Printf("create user: %v", err)
		platform.WriteError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	h.issue(w, http.StatusCreated, u)
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if err := platform.DecodeJSON(r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.normalize()
	if errs := in.validate(); len(errs) > 0 {
		platform.WriteValidation(w, errs)
		return
	}
	u, err := h.store.byEmail(r.Context(), in.Email)
	if err != nil && !errors.Is(err, ErrNotFound) {
		log.Printf("login lookup: %v", err)
		platform.WriteError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		platform.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	h.issue(w, http.StatusOK, u)
}

func (h handler) me(w http.ResponseWriter, r *http.Request) {
	u, err := h.store.byID(r.Context(), Caller(r).UserID)
	if errors.Is(err, ErrNotFound) {
		platform.WriteError(w, http.StatusUnauthorized, "account no longer exists")
		return
	}
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not load account")
		return
	}
	platform.WriteJSON(w, http.StatusOK, u)
}

func (h handler) listCouriers(w http.ResponseWriter, r *http.Request) {
	cs, err := h.store.couriers(r.Context())
	if err != nil {
		log.Printf("list couriers: %v", err)
		platform.WriteError(w, http.StatusInternalServerError, "could not load couriers")
		return
	}
	platform.WriteJSON(w, http.StatusOK, cs)
}

func SeedAdmin(ctx context.Context, d Deps, email, password string) error {
	s := store{db: d.DB}
	if _, err := s.byEmail(ctx, platform.NormalizeEmail(email)); err == nil {
		return nil
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.create(ctx, User{
		Name: "Administrator", Email: platform.NormalizeEmail(email), Phone: "01000000000", Role: RoleAdmin,
		PasswordHash: string(hash),
	})
	if err == nil {
		log.Printf("seeded admin account %s", email)
	}
	return err
}
