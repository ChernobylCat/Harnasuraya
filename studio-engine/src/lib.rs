//! Studio-Engine: High-performance document parsing library
//!
//! This crate provides PDF and DOCX parsing with OCR support,
//! designed to be called from Go via FFI.

pub mod models;
pub mod pdf;
pub mod docx;
pub mod ocr;
pub mod latex;
pub mod ffi;

pub use models::*;
