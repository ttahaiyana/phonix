package apperrors

import (
	"errors"
	"net/http"
)

const (
	DatabaseErr           = "database error"
	UncastedToUintErr     = "is uncasted to uint"
	InvalidJSONRequestErr = "provided JSON request is invalid"
	UnreachableUser       = "could not get user id"
)

type NotFoundError struct{ Msg string }

func (e NotFoundError) Error() string { return e.Msg }

type BadRequestError struct{ Msg string }

func (e BadRequestError) Error() string { return e.Msg }

type UnathorizedError struct{ Msg string }

func (e UnathorizedError) Error() string { return e.Msg }

func DefineError(err error) (int, string) {
	var notFoundError NotFoundError
	var badRequestErr BadRequestError
	var unathorizedErr UnathorizedError

	if errors.As(err, &notFoundError) {
		return http.StatusNotFound, err.Error()
	}

	if errors.As(err, &badRequestErr) {
		return http.StatusBadRequest, err.Error()
	}

	if errors.As(err, &unathorizedErr) {
		return http.StatusUnauthorized, err.Error()
	}

	return http.StatusInternalServerError, "database error"
}
