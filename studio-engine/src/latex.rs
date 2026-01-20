//! LaTeX processing module for formula handling.

use crate::models::{ParseError, ParseResultType};

/// LaTeX processor for validation and conversion
pub struct LatexProcessor;

impl LatexProcessor {
    /// Validate LaTeX syntax
    pub fn validate(latex: &str) -> bool {
        if latex.is_empty() {
            return true;
        }

        // Check balanced braces
        let mut brace_count = 0i32;
        for c in latex.chars() {
            match c {
                '{' => brace_count += 1,
                '}' => brace_count -= 1,
                _ => {}
            }
            if brace_count < 0 {
                return false;
            }
        }

        brace_count == 0
    }

    /// Normalize LaTeX (clean up common issues)
    pub fn normalize(latex: &str) -> String {
        latex
            .trim()
            .replace("  ", " ")
            .replace("\\\\", "\\")
    }

    /// Convert LaTeX to MathML
    pub fn to_mathml(latex: &str) -> ParseResultType<String> {
        // TODO: Implement using latex2mathml crate
        if latex.is_empty() {
            return Ok(String::new());
        }

        // Placeholder
        Ok(format!("<math>{}</math>", latex))
    }

    /// Extract inline formulas from text (between $ ... $)
    pub fn extract_inline(text: &str) -> Vec<(usize, usize, String)> {
        let mut formulas = vec![];
        let mut start = None;
        
        for (i, c) in text.char_indices() {
            if c == '$' {
                if let Some(s) = start {
                    let formula = text[s + 1..i].to_string();
                    formulas.push((s, i, formula));
                    start = None;
                } else {
                    start = Some(i);
                }
            }
        }

        formulas
    }

    /// Extract display formulas (between $$ ... $$)
    pub fn extract_display(text: &str) -> Vec<(usize, usize, String)> {
        let mut formulas = vec![];
        let mut chars: Vec<char> = text.chars().collect();
        let mut i = 0;

        while i < chars.len().saturating_sub(1) {
            if chars[i] == '$' && chars.get(i + 1) == Some(&'$') {
                // Found opening $$
                let start = i;
                i += 2;
                
                // Find closing $$
                while i < chars.len().saturating_sub(1) {
                    if chars[i] == '$' && chars.get(i + 1) == Some(&'$') {
                        let formula: String = chars[start + 2..i].iter().collect();
                        formulas.push((start, i + 1, formula));
                        i += 2;
                        break;
                    }
                    i += 1;
                }
            } else {
                i += 1;
            }
        }

        formulas
    }
}

/// Common LaTeX macros for educational content
pub struct EducationalMacros;

impl EducationalMacros {
    /// Get common Indonesian math vocabulary
    pub fn indonesian_math() -> Vec<(&'static str, &'static str)> {
        vec![
            ("\\jika", "\\text{Jika}"),
            ("\\maka", "\\text{maka}"),
            ("\\atau", "\\text{atau}"),
            ("\\dan", "\\text{dan}"),
            ("\\adalah", "\\text{adalah}"),
            ("\\tentukan", "\\text{Tentukan}"),
            ("\\hitunglah", "\\text{Hitunglah}"),
        ]
    }

    /// Expand custom macros
    pub fn expand(latex: &str) -> String {
        let mut result = latex.to_string();
        for (macro_name, expansion) in Self::indonesian_math() {
            result = result.replace(macro_name, expansion);
        }
        result
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_validate_balanced() {
        assert!(LatexProcessor::validate("\\frac{a}{b}"));
        assert!(LatexProcessor::validate("x^{2}"));
        assert!(LatexProcessor::validate(""));
    }

    #[test]
    fn test_validate_unbalanced() {
        assert!(!LatexProcessor::validate("\\frac{a}{b"));
        assert!(!LatexProcessor::validate("x^{2"));
        assert!(!LatexProcessor::validate("{{}"));
    }

    #[test]
    fn test_extract_inline() {
        let text = "The formula $x^2$ is quadratic and $y = mx + c$ is linear.";
        let formulas = LatexProcessor::extract_inline(text);
        assert_eq!(formulas.len(), 2);
        assert_eq!(formulas[0].2, "x^2");
        assert_eq!(formulas[1].2, "y = mx + c");
    }

    #[test]
    fn test_macro_expansion() {
        let input = "\\jika x > 0 \\maka y > 0";
        let expanded = EducationalMacros::expand(input);
        assert!(expanded.contains("\\text{Jika}"));
        assert!(expanded.contains("\\text{maka}"));
    }
}
