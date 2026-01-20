//! Data models for the Studio-Engine parsing system.

use serde::{Deserialize, Serialize};

/// A parsed question from a document
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ParsedQuestion {
    pub index: usize,
    pub content: QuestionContent,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub options: Vec<OptionContent>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub correct_key: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub difficulty: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub tags: Vec<String>,
}

/// Content of a question
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QuestionContent {
    pub text: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub latex: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub images: Vec<Image>,
}

/// An answer option
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OptionContent {
    pub key: String, // A, B, C, D
    pub text: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub latex: Option<String>,
}

/// An embedded image
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Image {
    pub url: String,
    pub alt_text: String,
    pub mime_type: String,
}

/// Complete parsing result
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ParseResult {
    pub document_id: String,
    pub page_count: usize,
    pub questions: Vec<ParsedQuestion>,
    pub metadata: DocumentMetadata,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub warnings: Vec<String>,
}

/// Document metadata
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DocumentMetadata {
    #[serde(skip_serializing_if = "Option::is_none")]
    pub title: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub subject: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub grade: Option<String>,
    pub detected_at: String,
}

/// Parsing options
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ParseOptions {
    #[serde(default)]
    pub enable_ocr: bool,
    #[serde(default = "default_language")]
    pub target_language: String,
    #[serde(default = "default_formula_mode")]
    pub formula_mode: String,
}

fn default_language() -> String {
    "id".to_string()
}

fn default_formula_mode() -> String {
    "latex".to_string()
}

impl Default for ParseOptions {
    fn default() -> Self {
        Self {
            enable_ocr: true,
            target_language: default_language(),
            formula_mode: default_formula_mode(),
        }
    }
}

/// Error types for parsing operations
#[derive(Debug, thiserror::Error)]
pub enum ParseError {
    #[error("Invalid document format: {0}")]
    InvalidFormat(String),

    #[error("PDF parsing failed: {0}")]
    PdfError(String),

    #[error("DOCX parsing failed: {0}")]
    DocxError(String),

    #[error("OCR processing failed: {0}")]
    OcrError(String),

    #[error("LaTeX conversion failed: {0}")]
    LatexError(String),

    #[error("IO error: {0}")]
    IoError(#[from] std::io::Error),
}

/// Result type for parsing operations
pub type ParseResultType<T> = Result<T, ParseError>;

/// Question detection pattern
#[derive(Debug, Clone)]
pub struct QuestionPattern {
    /// Regex pattern for question number (e.g., "1.", "Soal 1:", etc.)
    pub number_pattern: String,
    /// Regex pattern for options (e.g., "A.", "a)", etc.)
    pub option_pattern: String,
    /// Keywords indicating correct answer
    pub answer_indicators: Vec<String>,
}

impl Default for QuestionPattern {
    fn default() -> Self {
        Self {
            number_pattern: r"^(?:\d+[\.\)]\s*|Soal\s+\d+[:\.]?\s*)".to_string(),
            option_pattern: r"^[A-E][\.\)]\s*".to_string(),
            answer_indicators: vec![
                "Jawaban:".to_string(),
                "Kunci:".to_string(),
                "Answer:".to_string(),
            ],
        }
    }
}

/// Layout element detected in a document
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum LayoutElement {
    Header {
        text: String,
        level: u8,
    },
    Paragraph {
        text: String,
    },
    Question {
        number: usize,
        content: String,
    },
    Option {
        key: String,
        content: String,
    },
    Formula {
        latex: String,
        #[serde(skip_serializing_if = "Option::is_none")]
        image_fallback: Option<String>,
    },
    Image {
        url: String,
        alt_text: String,
    },
    Table {
        markdown: String,
    },
}

/// A page from a document
#[derive(Debug, Clone)]
pub struct DocumentPage {
    pub page_number: usize,
    pub elements: Vec<LayoutElement>,
    pub raw_text: String,
}
