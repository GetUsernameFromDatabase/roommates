package services

import (
	"context"
	"errors"
	"strings"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

// NormalizeEmail emails are stored lowercase (enforced by the users table)
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// BcryptCost is ~250ms per hash, see the auth rate limit in routes.go, tests lower it
var BcryptCost = 12

// compared against when the email is unknown,
// made once at start so it costs the same as a real hash
// (built at package init, so it keeps cost 12 even in tests)
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), BcryptCost)

func (s *DefaultService) RegisterUser(
	ctx *gin.Context,
	user dbqueries.InsertUserParams,
) (*pgtype.UUID, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), BcryptCost)
	if err != nil { // only happens if password is longer than 72 bytes
		log.Error().Err(err).Msg("error processing password")
		return nil, err
	}

	returnValue, err := s.db.InsertUser(ctx, dbqueries.InsertUserParams{
		Email:    NormalizeEmail(user.Email),
		Username: user.Username,
		Password: string(hashedPassword),
		Language: user.Language,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, g.ErrorAccountAlreadyExists
		}
		return nil, err
	}

	return &returnValue, nil
}

// PostgreSQL error codes https://www.postgresql.org/docs/current/errcodes-appendix.html
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}

// SetUserLanguage saves the language the user picked, it is put in the cookie on sign in
func (s *DefaultService) SetUserLanguage(
	ctx context.Context,
	userID pgtype.UUID,
	lang string,
) error {
	return s.db.SetUserLanguage(ctx, dbqueries.SetUserLanguageParams{ID: userID, Language: &lang})
}

func (s *DefaultService) ShouldUserBeSignedIn(
	ctx *gin.Context,
	req models.LoginRequest,
) (*dbqueries.GetUserCredentialsRow, error) {
	credsInDB, err := s.db.GetUserCredentials(ctx, NormalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// same cost as a real check, so timing does not show if the account exists
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return nil, g.ErrorInvalidCredential
		}
		return nil, err
	}

	// no need to check email as it's used to get stored credentials
	if err = bcrypt.CompareHashAndPassword([]byte(credsInDB.Password),
		[]byte(req.Password)); err != nil {
		return nil, g.ErrorInvalidCredential
	}

	return &credsInDB, nil
}
