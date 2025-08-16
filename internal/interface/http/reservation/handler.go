package reservation

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	ApplicationReservation "github.com/sebenitezg/hotel-booking-service/internal/application/reservation"
	DomainReservation "github.com/sebenitezg/hotel-booking-service/internal/domain/reservation"
	"github.com/sebenitezg/hotel-booking-service/internal/infrastructure/logger"
	"github.com/sebenitezg/hotel-booking-service/internal/infrastructure/server/rest"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/gofrs/uuid/v5"
	"go.uber.org/zap"
)

type ReservationController struct {
	validator          *validator.Validate
	reservationService *ApplicationReservation.ReservationService
	log                *zap.SugaredLogger
}

func NewController(
	server *rest.HTTPServer,
	validator *validator.Validate,
	reservationService *ApplicationReservation.ReservationService,
) *ReservationController {
	c := &ReservationController{
		validator:          validator,
		reservationService: reservationService,
		log:                logger.GetLogger(),
	}

	server.Router.Group(func(r chi.Router) {
		r.Get("/v1/reservations/{reservation_id}", c.handleGetReservation)
		r.Get("/v1/reservations/", c.handleListReservations)
		r.Post("/v1/reservations/", c.handleCreateReservation)
	})

	return c
}

func (c *ReservationController) handleGetReservation(w http.ResponseWriter, r *http.Request) {
	reservationID := chi.URLParam(r, "reservation_id")
	id, err := uuid.FromString(reservationID)
	if err != nil {
		c.log.Errorw("invalid reservation id", "reservationID", reservationID, "error", err)
		rest.RenderError(r.Context(), w, errors.New("invalid reservation id format"))
		return
	}
	reservation, err := c.reservationService.GetReservationByID(r.Context(), id)
	if err != nil {
		c.log.Errorw("error getting reservation", "reservationID", reservationID, "error", err)
		rest.RenderError(r.Context(), w, err)
		return
	}

	resp := ToReservationDTO(reservation)
	rest.RenderJSON(r.Context(), w, http.StatusOK, resp)
}

func (c *ReservationController) handleListReservations(w http.ResponseWriter, r *http.Request) {
	rest.RenderError(r.Context(), w, errors.New("not implemented"))
}

func (c *ReservationController) handleCreateReservation(w http.ResponseWriter, r *http.Request) {
	var payload CreateReservationDTO
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		c.log.Errorw("failed to decode request body", "error", err)
		rest.RenderError(r.Context(), w, err)
		return
	}
	if err := c.validator.Struct(payload); err != nil {
		c.log.Errorw("validation failure", "error", err)
		rest.RenderError(r.Context(), w, err)
		return
	}

	entity := DomainReservation.NewReservation(
		payload.RoomID,
		payload.RoomTypeID,
		payload.GuestID,
		time.Time(payload.StartDate),
		time.Time(payload.EndDate),
	)

	err := c.reservationService.CreateReservation(r.Context(), entity)
	if err != nil {
		c.log.Errorw("error creating reservation", "error", err)
		rest.RenderError(r.Context(), w, err)
		return
	}

	resp := ToReservationDTO(entity)
	rest.RenderJSON(r.Context(), w, http.StatusCreated, resp)
}
