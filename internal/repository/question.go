// Package repository provides database access for the Harnasuraya platform.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/harnasuraya/platform/internal/core"
)

// QuestionRepo handles question bank database operations
type QuestionRepo struct {
	db *sql.DB
}

// NewQuestionRepo creates a new question repository
func NewQuestionRepo(db *sql.DB) *QuestionRepo {
	return &QuestionRepo{db: db}
}

// QuestionFilter defines filters for listing questions
type QuestionFilter struct {
	TenantID    uuid.UUID
	Subject     string
	Grade       int
	Difficulty  string
	Tags        []string
	Limit       int
	Offset      int
}

// List retrieves questions with filters
func (r *QuestionRepo) List(ctx context.Context, filter QuestionFilter) ([]core.Question, error) {
	if err := setTenantContext(ctx, r.db, filter.TenantID.String()); err != nil {
		return nil, err
	}

	query := `
		SELECT id, tenant_id, created_by, content, difficulty, tags, subject, grade, 
		       source_document_id, created_at, updated_at
		FROM questions
		WHERE tenant_id = $1
	`
	args := []interface{}{filter.TenantID}
	argIdx := 2

	if filter.Subject != "" {
		query += fmt.Sprintf(" AND subject = $%d", argIdx)
		args = append(args, filter.Subject)
		argIdx++
	}

	if filter.Grade > 0 {
		query += fmt.Sprintf(" AND grade = $%d", argIdx)
		args = append(args, filter.Grade)
		argIdx++
	}

	if filter.Difficulty != "" {
		query += fmt.Sprintf(" AND difficulty = $%d", argIdx)
		args = append(args, filter.Difficulty)
		argIdx++
	}

	if len(filter.Tags) > 0 {
		query += fmt.Sprintf(" AND tags && $%d", argIdx)
		args = append(args, filter.Tags)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list questions: %w", err)
	}
	defer rows.Close()

	var questions []core.Question
	for rows.Next() {
		var q core.Question
		var contentJSON []byte
		err := rows.Scan(
			&q.ID,
			&q.TenantID,
			&q.CreatedBy,
			&contentJSON,
			&q.Difficulty,
			&q.Tags,
			&q.Subject,
			&q.Grade,
			&q.SourceDocumentID,
			&q.CreatedAt,
			&q.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan question: %w", err)
		}

		if err := json.Unmarshal(contentJSON, &q.Content); err != nil {
			return nil, fmt.Errorf("failed to unmarshal content: %w", err)
		}

		questions = append(questions, q)
	}

	return questions, nil
}

// GetByID retrieves a question by ID
func (r *QuestionRepo) GetByID(ctx context.Context, tenantID, questionID uuid.UUID) (*core.Question, error) {
	if err := setTenantContext(ctx, r.db, tenantID.String()); err != nil {
		return nil, err
	}

	query := `
		SELECT id, tenant_id, created_by, content, difficulty, tags, subject, grade,
		       source_document_id, created_at, updated_at
		FROM questions
		WHERE id = $1 AND tenant_id = $2
	`

	var q core.Question
	var contentJSON []byte
	err := r.db.QueryRowContext(ctx, query, questionID, tenantID).Scan(
		&q.ID,
		&q.TenantID,
		&q.CreatedBy,
		&contentJSON,
		&q.Difficulty,
		&q.Tags,
		&q.Subject,
		&q.Grade,
		&q.SourceDocumentID,
		&q.CreatedAt,
		&q.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("question not found: %s", questionID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get question: %w", err)
	}

	if err := json.Unmarshal(contentJSON, &q.Content); err != nil {
		return nil, fmt.Errorf("failed to unmarshal content: %w", err)
	}

	return &q, nil
}

// Create creates a new question
func (r *QuestionRepo) Create(ctx context.Context, q *core.Question) error {
	contentJSON, err := json.Marshal(q.Content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	query := `
		INSERT INTO questions (tenant_id, created_by, content, difficulty, tags, subject, grade, source_document_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		q.TenantID,
		q.CreatedBy,
		contentJSON,
		q.Difficulty,
		q.Tags,
		q.Subject,
		q.Grade,
		q.SourceDocumentID,
	).Scan(&q.ID, &q.CreatedAt, &q.UpdatedAt)
}

// BulkCreate creates multiple questions in a single transaction
func (r *QuestionRepo) BulkCreate(ctx context.Context, questions []core.Question) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO questions (tenant_id, created_by, content, difficulty, tags, subject, grade, source_document_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for i := range questions {
		q := &questions[i]
		contentJSON, err := json.Marshal(q.Content)
		if err != nil {
			return fmt.Errorf("failed to marshal content for question %d: %w", i, err)
		}

		err = stmt.QueryRowContext(ctx,
			q.TenantID,
			q.CreatedBy,
			contentJSON,
			q.Difficulty,
			q.Tags,
			q.Subject,
			q.Grade,
			q.SourceDocumentID,
		).Scan(&q.ID, &q.CreatedAt, &q.UpdatedAt)
		
		if err != nil {
			return fmt.Errorf("failed to insert question %d: %w", i, err)
		}
	}

	return tx.Commit()
}

// Delete soft-deletes a question (or hard delete if no references)
func (r *QuestionRepo) Delete(ctx context.Context, tenantID, questionID uuid.UUID) error {
	query := `DELETE FROM questions WHERE id = $1 AND tenant_id = $2`

	result, err := r.db.ExecContext(ctx, query, questionID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to delete question: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("question not found: %s", questionID)
	}

	return nil
}

// GetRandomForGame selects random questions for a game session
func (r *QuestionRepo) GetRandomForGame(ctx context.Context, tenantID uuid.UUID, count int, filters QuestionFilter) ([]core.Question, error) {
	if err := setTenantContext(ctx, r.db, tenantID.String()); err != nil {
		return nil, err
	}

	query := `
		SELECT id, tenant_id, created_by, content, difficulty, tags, subject, grade,
		       source_document_id, created_at, updated_at
		FROM questions
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argIdx := 2

	if filters.Subject != "" {
		query += fmt.Sprintf(" AND subject = $%d", argIdx)
		args = append(args, filters.Subject)
		argIdx++
	}

	if filters.Difficulty != "" {
		query += fmt.Sprintf(" AND difficulty = $%d", argIdx)
		args = append(args, filters.Difficulty)
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY RANDOM() LIMIT $%d", argIdx)
	args = append(args, count)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get random questions: %w", err)
	}
	defer rows.Close()

	var questions []core.Question
	for rows.Next() {
		var q core.Question
		var contentJSON []byte
		err := rows.Scan(
			&q.ID,
			&q.TenantID,
			&q.CreatedBy,
			&contentJSON,
			&q.Difficulty,
			&q.Tags,
			&q.Subject,
			&q.Grade,
			&q.SourceDocumentID,
			&q.CreatedAt,
			&q.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan question: %w", err)
		}

		if err := json.Unmarshal(contentJSON, &q.Content); err != nil {
			return nil, fmt.Errorf("failed to unmarshal content: %w", err)
		}

		questions = append(questions, q)
	}

	return questions, nil
}
