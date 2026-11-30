// Package lgpdmask detects and masks Brazilian personal data (PII) in free
// text before it is sent to an LLM or written to logs, and restores it
// afterwards.
//
// Supported data: CPF, CNPJ (numeric and the new alphanumeric format),
// e-mail, Brazilian phone numbers, CEP and payment card numbers. Document
// numbers are validated by their check digits (CPF, CNPJ, Luhn for cards),
// which keeps false positives low.
//
// Two modes are available:
//
//   - Mask replaces each value with a stable token such as [CPF_1] and
//     records the mapping in a Vault, so the original data can be restored
//     in the model's answer with Vault.Unmask.
//   - Redact replaces each value with its kind label, such as [CPF], and
//     keeps nothing.
//
// A Masker is immutable and safe for concurrent use. A Vault is safe for
// concurrent use and is meant to live for one conversation or request.
package lgpdmask
