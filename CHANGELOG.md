# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-03-09

### Added
- Initial release of Google Form Auto-Fill tool
- Excel file reader with support for .xlsx format
- Google Form submission with configurable retry mechanism
- Batch submission with configurable delays between submissions
- Dry-run mode for validation without submission
- Comprehensive logging with zap logger
- Configuration management via environment variables
- Command-line flags for custom file and sheet selection
- Graceful shutdown on interrupt signals
- Support for both entry ID headers and custom column mapping
- Detailed documentation:
  - Quick Start Guide
  - Field Mapping Guide
  - Template Guide
  - README with troubleshooting
- Unit tests for core modules
- Makefile for common development tasks
- GitHub Actions CI/CD pipeline
- Docker support (planned for future release)

### Features
- **Excel Reading:** Read data from Excel files with multiple sheet support
- **Form Submission:** Automated submission to Google Forms via HTTP POST
- **Retry Logic:** Configurable retry mechanism for failed submissions
- **Rate Limiting:** Configurable delays to respect API limits
- **Error Handling:** Comprehensive error reporting and logging
- **Validation:** Dry-run mode to validate data before submission
- **Flexibility:** Support for custom field mappings

### Developer Experience
- Clear project structure following Go best practices
- Comprehensive test coverage
- Linting with golangci-lint
- Easy setup with Make commands
- Detailed code documentation

## [Unreleased]

### Planned Features
- [ ] Support for multiple file formats (CSV, JSON)
- [ ] GUI interface for non-technical users
- [ ] Progress bar for batch submissions
- [ ] Resume capability for interrupted submissions
- [ ] Template generator based on form URL
- [ ] Automatic field ID extraction from form HTML
- [ ] Support for file uploads to forms
- [ ] Database storage for submission history
- [ ] API endpoint for remote triggering
- [ ] Docker container support
- [ ] Kubernetes deployment manifests
- [ ] Metrics and monitoring integration
- [ ] Webhook notifications on completion
- [ ] Schedule submissions with cron-like syntax

### Known Limitations
- Currently only supports .xlsx Excel format
- Manual field ID identification required
- No support for file upload questions
- Limited support for complex question types (matrix, grid)
- No built-in form field discovery

---

## Version History

- **1.0.0** - Initial stable release with core functionality
