// Package studio provides the Studio-Engine interface for document parsing.
// The actual parsing is performed by a Rust library via FFI.
package studio

import (
	"context"
	"io"
	"time"
)

// ParsedQuestion represents a single extracted question from a document
type ParsedQuestion struct {
	Index      int             `json:"index"`
	Content    QuestionContent `json:"content"`
	Options    []OptionContent `json:"options,omitempty"`
	CorrectKey string          `json:"correct_key,omitempty"`
	Difficulty string          `json:"difficulty,omitempty"`
	Tags       []string        `json:"tags,omitempty"`
}

// QuestionContent holds the content of a question
type QuestionContent struct {
	Text   string  `json:"text"`             // Plain text portion
	LaTeX  string  `json:"latex,omitempty"`  // LaTeX formula
	Images []Image `json:"images,omitempty"` // Embedded images
}

// OptionContent holds a single answer option
type OptionContent struct {
	Key   string `json:"key"` // A, B, C, D
	Text  string `json:"text"`
	LaTeX string `json:"latex,omitempty"`
}

// Image represents an embedded image
type Image struct {
	URL      string `json:"url"`
	AltText  string `json:"alt_text"`
	MimeType string `json:"mime_type"`
}

// ParseResult is the complete output of document parsing
type ParseResult struct {
	DocumentID string           `json:"document_id"`
	PageCount  int              `json:"page_count"`
	Questions  []ParsedQuestion `json:"questions"`
	Metadata   DocumentMetadata `json:"metadata"`
	Warnings   []string         `json:"warnings,omitempty"`
}

// DocumentMetadata holds extracted document metadata
type DocumentMetadata struct {
	Title      string `json:"title,omitempty"`
	Subject    string `json:"subject,omitempty"`
	Grade      string `json:"grade,omitempty"`
	DetectedAt string `json:"detected_at"`
}

// ParseInput defines the input for document parsing
type ParseInput struct {
	TenantID     string
	UploaderID   string
	FileReader   io.Reader
	FileName     string
	ContentType  string // application/pdf, application/vnd.openxmlformats-...
	OutputFormat string // json, latex, markdown
	Options      ParseOptions
}

// ParseOptions configures parsing behavior
type ParseOptions struct {
	EnableOCR      bool   `json:"enable_ocr"`
	TargetLanguage string `json:"target_language"` // id, en
	FormulaMode    string `json:"formula_mode"`    // latex, mathml, image
}

// ParseStatus represents the current status of a parsing job
type ParseStatus struct {
	JobID         string  `json:"job_id"`
	State         string  `json:"state"` // pending, processing, completed, failed
	Progress      float64 `json:"progress"`
	EstimatedSecs int     `json:"estimated_seconds"`
	Error         string  `json:"error,omitempty"`
}

// ParserService abstracts the Rust parsing engine
type ParserService interface {
	// ParseDocument initiates async parsing of an uploaded document
	// Returns a job ID for status polling
	ParseDocument(ctx context.Context, input ParseInput) (jobID string, err error)

	// GetParseStatus checks the status of a parsing job
	GetParseStatus(ctx context.Context, jobID string) (ParseStatus, error)

	// GetParseResult retrieves the completed parse result
	// Returns ErrJobNotComplete if still processing
	GetParseResult(ctx context.Context, jobID string) (*ParseResult, error)

	// CancelJob cancels an in-progress parsing job
	CancelJob(ctx context.Context, jobID string) error
}

// JobState represents the state of a parsing job
type JobState string

const (
	JobStatePending    JobState = "pending"
	JobStateProcessing JobState = "processing"
	JobStateCompleted  JobState = "completed"
	JobStateFailed     JobState = "failed"
	JobStateCancelled  JobState = "cancelled"
)

// Job represents a parsing job stored in Redis
type Job struct {
	ID            string       `json:"id"`
	TenantID      string       `json:"tenant_id"`
	UploaderID    string       `json:"uploader_id"`
	FileName      string       `json:"file_name"`
	ContentType   string       `json:"content_type"`
	State         JobState     `json:"state"`
	Progress      float64      `json:"progress"`
	OutputFormat  string       `json:"output_format"`
	Options       ParseOptions `json:"options"`
	ResultPath    string       `json:"result_path,omitempty"` // S3 path
	Error         string       `json:"error,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
	StartedAt     *time.Time   `json:"started_at,omitempty"`
	CompletedAt   *time.Time   `json:"completed_at,omitempty"`
}
