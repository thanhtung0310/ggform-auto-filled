package form

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

// Submitter handles submitting data to Google Forms
type Submitter struct {
	formURL    string
	client     *http.Client
	logger     *zap.Logger
	maxRetries int
}

// NewSubmitter creates a new form submitter
func NewSubmitter(formURL string, logger *zap.Logger, maxRetries int) *Submitter {
	// Use a cookie jar to maintain session across requests
	jar, _ := cookiejar.New(nil)
	return &Submitter{
		formURL: formURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Don't follow redirects, Google Forms redirects after successful submission
				return http.ErrUseLastResponse
			},
		},
		logger:     logger,
		maxRetries: maxRetries,
	}
}

// SubmitResponse submits a single response to the Google Form
// data: map of form field IDs (entry.XXXXX) to values
func (s *Submitter) SubmitResponse(ctx context.Context, data map[string]string) error {
	if len(data) == 0 {
		return fmt.Errorf("no data to submit")
	}

	// Build form data, filtering out empty values
	formData := url.Values{}
	for fieldID, value := range data {
		// Only include non-empty values in the submission
		trimmedValue := strings.TrimSpace(value)
		if trimmedValue == "" {
			s.logger.Debug("skipping empty field value",
				zap.String("field_id", fieldID))
			continue
		}
		formData.Set(fieldID, trimmedValue)
	}

	// Log the submission data (for debugging)
	s.logger.Debug("preparing form submission",
		zap.Int("field_count", len(formData)))

	if len(formData) == 0 {
		return fmt.Errorf("all fields are empty after trimming")
	}

	var lastErr error
	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Info("retrying form submission",
				zap.Int("attempt", attempt),
				zap.Int("max_retries", s.maxRetries))
			time.Sleep(time.Second * time.Duration(attempt))
		}

		err := s.submitWithBrowser(ctx, formData)
		if err == nil {
			return nil
		}

		lastErr = err
		s.logger.Warn("form submission failed",
			zap.Int("attempt", attempt+1),
			zap.Error(err))
	}

	return fmt.Errorf("failed after %d retries: %w", s.maxRetries, lastErr)
}

func (s *Submitter) submitOnce(ctx context.Context, formData url.Values) error {
	formData = s.withGoogleFormMeta(ctx, formData)

	// First, visit viewform to establish session/cookies
	viewURL := strings.Replace(s.formURL, "/formResponse", "/viewform", 1)
	viewReq, _ := http.NewRequestWithContext(ctx, "GET", viewURL, nil)
	viewReq.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	if viewResp, err := s.client.Do(viewReq); err == nil {
		io.ReadAll(viewResp.Body)
		viewResp.Body.Close()
	}

	// Now POST with established session
	formData.Set("submit", "Submit")

	req, err := http.NewRequestWithContext(ctx, "POST", s.formURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", viewURL)
	req.Header.Set("Origin", "https://docs.google.com")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to submit form: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Check response status
	// Google Forms typically returns 200 or redirects (3xx) on success
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		if editURL := extractEditResponseURL(string(body)); editURL != "" {
			s.logger.Info("google form response edit URL",
				zap.String("edit_url", editURL))
			blank, verifyErr := s.isEditResponseBlank(ctx, editURL)
			if verifyErr != nil {
				return fmt.Errorf("failed to verify edit response: %w", verifyErr)
			}
			if blank {
				return fmt.Errorf("google form saved blank response (data-response marker is empty)")
			}
		}
		s.logger.Debug("form submission successful",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)))
		return nil
	}

	return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
}

func (s *Submitter) submitWithBrowser(ctx context.Context, formData url.Values) error {
	viewURL := strings.Replace(s.formURL, "/formResponse", "/viewform", 1)
	prefillURL := viewURL + "?" + formData.Encode()

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Headless,
			chromedp.DisableGPU,
			chromedp.NoDefaultBrowserCheck,
			chromedp.NoFirstRun,
		)...,
	)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	timeoutCtx, cancelTimeout := context.WithTimeout(browserCtx, 90*time.Second)
	defer cancelTimeout()

	if err := chromedp.Run(timeoutCtx,
		chromedp.Navigate(prefillURL),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("failed to open form: %w", err)
	}
	// Google Forms UI often renders asynchronously; give it a short settle time.
	time.Sleep(2 * time.Second)

	for step := 0; step < 12; step++ {
		labels, _ := collectButtonLabels(timeoutCtx)
		if len(labels) == 0 {
			time.Sleep(1200 * time.Millisecond)
			continue
		}

		submitted, err := clickByText(timeoutCtx, []string{"Gửi", "Submit"})
		if err != nil {
			return err
		}
		if submitted {
			time.Sleep(1200 * time.Millisecond)
			var html string
			if err := chromedp.Run(timeoutCtx, chromedp.OuterHTML("html", &html, chromedp.ByQuery)); err != nil {
				return fmt.Errorf("failed to read submit response: %w", err)
			}
			if editURL := extractEditResponseURL(html); editURL != "" {
				s.logger.Info("google form response edit URL",
					zap.String("edit_url", editURL))
			}
			if strings.Contains(html, "ANH/CHỊ ĐÃ HOÀN THÀNH KHẢO SÁT") || strings.Contains(html, "Your response has been recorded") || strings.Contains(html, "form_confirm") {
				return nil
			}
			return fmt.Errorf("submit clicked but confirmation not detected")
		}

		next, err := clickByText(timeoutCtx, []string{"Tiếp", "Tiếp theo", "Next"})
		if err != nil {
			return err
		}
		if !next {
			labels, _ := collectButtonLabels(timeoutCtx)
			s.logger.Warn("could not find next button on current page",
				zap.Int("step", step),
				zap.Strings("visible_button_labels", labels))
			break
		}
		time.Sleep(700 * time.Millisecond)
	}

	return fmt.Errorf("could not reach submit button across form pages")
}

func collectButtonLabels(ctx context.Context) ([]string, error) {
	js := `(() => {
		const isVisible = (el) => !!(el && (el.offsetWidth || el.offsetHeight || el.getClientRects().length));
		const nodes = Array.from(document.querySelectorAll('button, [role="button"], div[jsname="OCpkoe"], div[jsname="M2UYVd"]'));
		const labels = [];
		for (const el of nodes) {
			if (!isVisible(el)) continue;
			const txt = (el.innerText || el.textContent || el.getAttribute('aria-label') || '').replace(/\s+/g, ' ').trim();
			if (txt) labels.push(txt);
		}
		return labels;
	})()`

	var labels []string
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &labels)); err != nil {
		return nil, err
	}
	return labels, nil
}

func clickByText(ctx context.Context, texts []string) (bool, error) {
	quoted := make([]string, 0, len(texts))
	for _, t := range texts {
		quoted = append(quoted, fmt.Sprintf("%q", t))
	}
	js := fmt.Sprintf(`(() => {
		const wanted = [%s].map(v => v.toLowerCase());
		const normalize = (s) => (s || '').replace(/\s+/g, ' ').trim().toLowerCase();
		const isVisible = (el) => !!(el && (el.offsetWidth || el.offsetHeight || el.getClientRects().length));
		const nodes = Array.from(document.querySelectorAll('button, [role="button"], div[jsname="OCpkoe"], div[jsname="M2UYVd"]'));
		for (const el of nodes) {
			if (!isVisible(el)) continue;
			const txt = normalize(el.innerText || el.textContent || el.getAttribute('aria-label') || '');
			if (!txt) continue;
			if (wanted.some(w => txt === w || txt.includes(w))) {
				el.click();
				return true;
			}
		}

		const wantsNext = wanted.some(w => w === 'tiếp' || w === 'next');
		if (wantsNext) {
			const nextBtn = document.querySelector('div[jsname="OCpkoe"]');
			if (nextBtn) {
				nextBtn.click();
				return true;
			}
		}

		const wantsSubmit = wanted.some(w => w === 'gửi' || w === 'submit');
		if (wantsSubmit) {
			const submitBtn = document.querySelector('div[jsname="M2UYVd"]');
			if (submitBtn) {
				submitBtn.click();
				return true;
			}
		}

		return false;
	})()`, strings.Join(quoted, ","))

	var clicked bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &clicked)); err != nil {
		return false, err
	}
	return clicked, nil
}

func extractEditResponseURL(html string) string {
	re := regexp.MustCompile(`https://docs\.google\.com/forms/d/e/[^"\s]+edit2=[^"\s]+`)
	match := re.FindString(html)
	if match == "" {
		return ""
	}
	return strings.ReplaceAll(match, "&amp;", "&")
}

func (s *Submitter) withGoogleFormMeta(ctx context.Context, original url.Values) url.Values {
	meta := s.fetchGoogleFormMeta(ctx)
	if len(meta) == 0 {
		return original
	}

	cloned := url.Values{}
	for k, v := range original {
		vv := make([]string, len(v))
		copy(vv, v)
		cloned[k] = vv
	}

	for k, v := range meta {
		if _, exists := cloned[k]; !exists && v != "" {
			cloned.Set(k, v)
		}
	}

	return cloned
}

func (s *Submitter) fetchGoogleFormMeta(ctx context.Context) map[string]string {
	viewURL := strings.Replace(s.formURL, "/formResponse", "/viewform", 1)
	req, err := http.NewRequestWithContext(ctx, "GET", viewURL, nil)
	if err != nil {
		return map[string]string{}
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return map[string]string{}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return map[string]string{}
	}

	return extractHiddenInputs(string(body))
}

func extractHiddenInputs(html string) map[string]string {
	re := regexp.MustCompile(`<input[^>]*type="hidden"[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	matches := re.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return map[string]string{}
	}

	hidden := make(map[string]string)
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		name := strings.TrimSpace(m[1])
		value := strings.TrimSpace(m[2])
		if name == "" {
			continue
		}
		hidden[name] = strings.ReplaceAll(value, "&amp;", "&")
	}

	return hidden
}

func (s *Submitter) isEditResponseBlank(ctx context.Context, editURL string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", editURL, nil)
	if err != nil {
		return true, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return true, err
	}
	html := string(body)
	return strings.Contains(html, `data-response="%.@.]"`), nil
}

// SubmitBatch submits multiple responses with a delay between each submission
func (s *Submitter) SubmitBatch(ctx context.Context, responses []map[string]string, delay time.Duration) (*BatchResult, error) {
	result := &BatchResult{
		Total:      len(responses),
		Successful: 0,
		Failed:     0,
		Errors:     make([]SubmissionError, 0),
	}

	for i, data := range responses {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		s.logger.Info("submitting form response",
			zap.Int("index", i+1),
			zap.Int("total", len(responses)))

		err := s.SubmitResponse(ctx, data)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, SubmissionError{
				Index: i,
				Data:  data,
				Error: err,
			})
			s.logger.Error("failed to submit response",
				zap.Int("index", i+1),
				zap.Error(err))
		} else {
			result.Successful++
			s.logger.Info("successfully submitted response",
				zap.Int("index", i+1))
		}

		// Delay between submissions (except for the last one)
		if i < len(responses)-1 && delay > 0 {
			s.logger.Debug("waiting before next submission",
				zap.Duration("delay", delay))
			time.Sleep(delay)
		}
	}

	return result, nil
}

// BatchResult holds the results of a batch submission
type BatchResult struct {
	Total      int
	Successful int
	Failed     int
	Errors     []SubmissionError
}

// SubmissionError represents an error that occurred during submission
type SubmissionError struct {
	Index int
	Data  map[string]string
	Error error
}

// GetFormFieldIDs extracts field IDs from the form URL (helper function)
// This is a placeholder - in practice, you'd need to inspect the form HTML
func GetFormFieldIDs(formViewURL string) ([]string, error) {
	// This would require fetching and parsing the form HTML
	// For now, return an empty list
	// Users need to manually identify field IDs from the form source
	return []string{}, fmt.Errorf("field ID extraction not implemented - please manually identify field IDs from form source")
}
