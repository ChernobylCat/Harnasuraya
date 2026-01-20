//! FFI interface for Go integration.
//!
//! This module provides C-compatible functions that can be called from Go
//! via cgo or through a shared library.

use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::ptr;

use crate::models::{ParseOptions, ParseResult, ParsedQuestion};
use crate::pdf::PdfParser;
use crate::docx::DocxParser;

/// Parse result returned to Go
#[repr(C)]
pub struct FfiParseResult {
    /// JSON-encoded result (null-terminated C string)
    pub json_result: *mut c_char,
    /// Error message if any (null-terminated C string, null if success)
    pub error: *mut c_char,
    /// Number of questions parsed
    pub question_count: i32,
}

/// Parse options from Go
#[repr(C)]
pub struct FfiParseOptions {
    pub enable_ocr: bool,
    pub target_language: *const c_char,
    pub formula_mode: *const c_char,
}

/// Parse a document and return structured JSON
///
/// # Safety
///
/// This function is unsafe because it:
/// - Dereferences raw pointers from Go
/// - Returns heap-allocated strings that must be freed by Go
#[no_mangle]
pub unsafe extern "C" fn studio_parse_document(
    data: *const u8,
    data_len: usize,
    content_type: *const c_char,
    options: FfiParseOptions,
) -> FfiParseResult {
    // Validate input pointers
    if data.is_null() || content_type.is_null() {
        return FfiParseResult {
            json_result: ptr::null_mut(),
            error: string_to_c("Invalid input: null pointer".to_string()),
            question_count: 0,
        };
    }

    // Convert content type
    let content_type_str = match CStr::from_ptr(content_type).to_str() {
        Ok(s) => s,
        Err(_) => {
            return FfiParseResult {
                json_result: ptr::null_mut(),
                error: string_to_c("Invalid content type encoding".to_string()),
                question_count: 0,
            };
        }
    };

    // Create slice from raw pointer
    let data_slice = std::slice::from_raw_parts(data, data_len);

    // Parse based on content type
    let result = match content_type_str {
        "application/pdf" => parse_pdf(data_slice),
        "application/vnd.openxmlformats-officedocument.wordprocessingml.document" => {
            parse_docx(data_slice)
        }
        _ => Err(format!("Unsupported content type: {}", content_type_str)),
    };

    match result {
        Ok(parse_result) => {
            let question_count = parse_result.questions.len() as i32;
            match serde_json::to_string(&parse_result) {
                Ok(json) => FfiParseResult {
                    json_result: string_to_c(json),
                    error: ptr::null_mut(),
                    question_count,
                },
                Err(e) => FfiParseResult {
                    json_result: ptr::null_mut(),
                    error: string_to_c(format!("JSON serialization error: {}", e)),
                    question_count: 0,
                },
            }
        }
        Err(e) => FfiParseResult {
            json_result: ptr::null_mut(),
            error: string_to_c(e),
            question_count: 0,
        },
    }
}

/// Free a string allocated by Rust
///
/// # Safety
///
/// The pointer must have been allocated by this library
#[no_mangle]
pub unsafe extern "C" fn studio_free_string(s: *mut c_char) {
    if !s.is_null() {
        drop(CString::from_raw(s));
    }
}

/// Free a parse result
///
/// # Safety
///
/// The result must have been returned by `studio_parse_document`
#[no_mangle]
pub unsafe extern "C" fn studio_free_result(result: FfiParseResult) {
    studio_free_string(result.json_result);
    studio_free_string(result.error);
}

/// Get library version
#[no_mangle]
pub extern "C" fn studio_version() -> *const c_char {
    static VERSION: &[u8] = b"0.1.0\0";
    VERSION.as_ptr() as *const c_char
}

// Internal helpers

fn parse_pdf(data: &[u8]) -> Result<ParseResult, String> {
    let parser = PdfParser::new();
    let pages = parser.parse(data).map_err(|e| e.to_string())?;

    // TODO: Convert pages to ParseResult
    Ok(ParseResult {
        document_id: uuid::Uuid::new_v4().to_string(),
        page_count: pages.len(),
        questions: vec![],
        metadata: crate::models::DocumentMetadata {
            title: None,
            subject: None,
            grade: None,
            detected_at: chrono::Utc::now().to_rfc3339(),
        },
        warnings: vec![],
    })
}

fn parse_docx(data: &[u8]) -> Result<ParseResult, String> {
    let parser = DocxParser::new();
    let pages = parser.parse(data).map_err(|e| e.to_string())?;

    // TODO: Convert pages to ParseResult
    Ok(ParseResult {
        document_id: uuid::Uuid::new_v4().to_string(),
        page_count: pages.len(),
        questions: vec![],
        metadata: crate::models::DocumentMetadata {
            title: None,
            subject: None,
            grade: None,
            detected_at: chrono::Utc::now().to_rfc3339(),
        },
        warnings: vec![],
    })
}

fn string_to_c(s: String) -> *mut c_char {
    match CString::new(s) {
        Ok(cs) => cs.into_raw(),
        Err(_) => ptr::null_mut(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_version() {
        let version = studio_version();
        assert!(!version.is_null());
    }
}
