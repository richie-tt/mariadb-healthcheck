package mariadb_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/richie-tt/mariadb-healthcheck/internal/mariadb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uuidColumn is the status table column that the mocked SELECT returns.
// It is shared by the tests of this package.
const uuidColumn = "uuid"

func TestInsertRow(t *testing.T) {
	t.Run("should return error if insert fails", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectExec("INSERT INTO status (uuid) VALUES (?)").
			WithArgs("1").
			WillReturnError(errors.New("insert failed"))

		err = mariadb.InsertRow(t.Context(), db, "1")

		require.NoError(t, mock.ExpectationsWereMet())
		require.Error(t, err)
		assert.ErrorContains(t, err, "InsertRow")
	})

	t.Run("should insert row successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectExec("INSERT INTO status (uuid) VALUES (?)").
			WithArgs("1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		err = mariadb.InsertRow(t.Context(), db, "1")

		require.NoError(t, mock.ExpectationsWereMet())
		assert.NoError(t, err)
	})
}

func TestSelectRow(t *testing.T) {
	t.Run("should select row successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery("SELECT uuid FROM status WHERE uuid = ?").
			WithArgs("1").
			WillReturnRows(sqlmock.NewRows([]string{uuidColumn}).AddRow("1"))

		row, err := mariadb.SelectRow(t.Context(), db, "1")

		require.NoError(t, mock.ExpectationsWereMet())
		assert.NoError(t, err)
		assert.NotNil(t, row)
	})

	t.Run("should return error if select fails", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery("SELECT uuid FROM status WHERE uuid = ?").
			WithArgs("1").
			WillReturnError(errors.New("select failed"))

		_, err = mariadb.SelectRow(t.Context(), db, "1")

		require.NoError(t, mock.ExpectationsWereMet())
		require.Error(t, err)
		assert.ErrorContains(t, err, "SelectRow")
	})
}

func TestDeleteRow(t *testing.T) {
	t.Run("should delete row successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectExec("DELETE FROM status WHERE uuid = ?").
			WithArgs("1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		err = mariadb.DeleteRow(t.Context(), db, "1")

		require.NoError(t, mock.ExpectationsWereMet())
		assert.NoError(t, err)
	})

	t.Run("should return error if delete fails", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		if err != nil {
			t.Fatalf("failed to create mock database: %v", err)
		}
		defer db.Close()

		mock.ExpectExec("DELETE FROM status WHERE uuid = ?").
			WithArgs("1").
			WillReturnError(errors.New("delete failed"))

		err = mariadb.DeleteRow(t.Context(), db, "1")

		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
		assert.ErrorContains(t, err, "DeleteRow")
	})
}
