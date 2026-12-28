package client

import (
	"encoding/json"
	"strings"
)

// MeInfo describes the authenticated account.
type MeInfo struct {
	Authenticated         bool   `json:"authenticated"`
	LegacyBackend         bool   `json:"legacy_backend,omitempty"`
	ID                    uint64 `json:"id,omitempty"`
	Username              string `json:"username,omitempty"`
	Email                 string `json:"email,omitempty"`
	Balance               int64  `json:"balance,omitempty"`
	ReservedBalance       int64  `json:"reserved_balance,omitempty"`
	AvailableBalance      int64  `json:"available_balance,omitempty"`
	DefaultTaskVisibility string `json:"default_task_visibility,omitempty"`
	Note                  string `json:"note,omitempty"`
}

// SubmitAnalysisResponse wraps POST /api/v1/analysis.
type SubmitAnalysisResponse struct {
	Message      string         `json:"message"`
	Reused       bool           `json:"reused"`
	ExtractedURL string         `json:"extracted_url"`
	Analysis     AnalysisDetail `json:"analysis"`
}

// AnalysisDetail unifies camelCase (TaskDetailResponse) and snake_case (VideoAnalysis) payloads.
type AnalysisDetail struct {
	ID                uint64   `json:"id"`
	TaskID            string   `json:"task_id"`
	URL               string   `json:"url,omitempty"`
	Status            string   `json:"status"`
	Visibility        string   `json:"visibility,omitempty"`
	ProgressStage     string   `json:"progress_stage,omitempty"`
	ProgressMessage   string   `json:"progress_message,omitempty"`
	ProgressPercent   int      `json:"progress_percent,omitempty"`
	Title             string   `json:"title,omitempty"`
	Author            string   `json:"author,omitempty"`
	AuthorID          string   `json:"author_id,omitempty"`
	Description       string   `json:"description,omitempty"`
	Summary           string   `json:"summary,omitempty"`
	Keywords          string   `json:"keywords,omitempty"`
	Tags              []string `json:"tags,omitempty"`
	TranscriptionText string   `json:"transcription_text,omitempty"`
	AIResponse        string   `json:"ai_response,omitempty"`
	ErrorMessage      string   `json:"error_message,omitempty"`
	BestResult        string   `json:"best_result,omitempty"`
	CreatedAt         string   `json:"created_at,omitempty"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
	ProcessedAt       string   `json:"processed_at,omitempty"`
}

func (d *AnalysisDetail) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID                uint64   `json:"id"`
		TaskIDCamel       string   `json:"taskId"`
		TaskIDSnake       string   `json:"task_id"`
		URL               string   `json:"url"`
		Status            string   `json:"status"`
		Visibility        string   `json:"visibility"`
		ProgressStage     string   `json:"progress_stage"`
		ProgressMessage   string   `json:"progress_message"`
		ProgressPercent   int      `json:"progress_percent"`
		Title             string   `json:"title"`
		Author            string   `json:"author"`
		AuthorID          string   `json:"authorId"`
		AuthorIDSnake     string   `json:"author_id"`
		Description       string   `json:"description"`
		Summary           string   `json:"summary"`
		Keywords          string   `json:"keywords"`
		Tags              []string `json:"tags"`
		TranscriptionCam  string   `json:"transcriptionText"`
		TranscriptionSnk  string   `json:"transcription_text"`
		AIResponseCam     string   `json:"aiResponse"`
		AIResponseSnk     string   `json:"ai_response"`
		ErrorMessageCam   string   `json:"errorMessage"`
		ErrorMessageSnk   string   `json:"error_message"`
		CreatedAtCam      string   `json:"createdAt"`
		CreatedAtSnk      string   `json:"created_at"`
		UpdatedAtCam      string   `json:"updatedAt"`
		UpdatedAtSnk      string   `json:"updated_at"`
		ProcessedAtCam    string   `json:"processedAt"`
		ProcessedAtSnk    string   `json:"processed_at"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	d.ID = raw.ID
	d.TaskID = firstNonEmpty(raw.TaskIDCamel, raw.TaskIDSnake)
	d.URL = raw.URL
	d.Status = raw.Status
	d.Visibility = raw.Visibility
	d.ProgressStage = raw.ProgressStage
	d.ProgressMessage = raw.ProgressMessage
	d.ProgressPercent = raw.ProgressPercent
	d.Title = raw.Title
	d.Author = raw.Author
	d.AuthorID = firstNonEmpty(raw.AuthorID, raw.AuthorIDSnake)
	d.Description = raw.Description
	d.Summary = raw.Summary
	d.Keywords = raw.Keywords
	d.Tags = raw.Tags
	d.TranscriptionText = firstNonEmpty(raw.TranscriptionCam, raw.TranscriptionSnk)
	d.AIResponse = firstNonEmpty(raw.AIResponseCam, raw.AIResponseSnk)
	d.ErrorMessage = firstNonEmpty(raw.ErrorMessageCam, raw.ErrorMessageSnk)
	d.CreatedAt = firstNonEmpty(raw.CreatedAtCam, raw.CreatedAtSnk)
	d.UpdatedAt = firstNonEmpty(raw.UpdatedAtCam, raw.UpdatedAtSnk)
	d.ProcessedAt = firstNonEmpty(raw.ProcessedAtCam, raw.ProcessedAtSnk)
	d.ComputeBestResult()
	return nil
}

// ComputeBestResult populates BestResult using summary > ai_response > transcription_text.
func (d *AnalysisDetail) ComputeBestResult() {
	d.BestResult = firstNonEmpty(d.Summary, d.AIResponse, d.TranscriptionText)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// TaskSummary represents one item in GET /api/v1/tasks.
type TaskSummary struct {
	ID          uint64   `json:"id"`
	TaskID      string   `json:"taskId"`
	URL         string   `json:"url"`
	Visibility  string   `json:"visibility"`
	Status      string   `json:"status"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Tags        []string `json:"tags"`
	Author      string   `json:"author"`
	AuthorID    string   `json:"authorId"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
	ProcessedAt string   `json:"processedAt,omitempty"`
}

// TaskListResponse wraps GET /api/v1/tasks.
type TaskListResponse struct {
	Tasks      []TaskSummary `json:"tasks"`
	Total      int64         `json:"total"`
	Page       int           `json:"page"`
	PageSize   int           `json:"pageSize"`
	TotalPages int           `json:"totalPages"`
}

// DownloadURLQualityGroup represents download URLs grouped by quality.
type DownloadURLQualityGroup struct {
	Quality      string   `json:"quality"`
	DownloadURLs []string `json:"download_urls"`
}

// VideoDownloadURLResponse wraps POST /api/v1/video/download-url.
type VideoDownloadURLResponse struct {
	DownloadURL           string                    `json:"download_url"`
	DownloadURLs          []string                  `json:"download_urls"`
	DownloadURLsByQuality []DownloadURLQualityGroup `json:"download_urls_by_quality"`
	ExtractedURL          string                    `json:"extracted_url"`
	Cost                  int64                     `json:"cost"`
}

// DownloadResult describes a completed local download.
type DownloadResult struct {
	OutputPath   string `json:"output_path"`
	Bytes        int64  `json:"bytes"`
	Quality      string `json:"quality"`
	SourceURL    string `json:"source_url"`
	ExtractedURL string `json:"extracted_url"`
	Cost         int64  `json:"cost"`
}

// DouyinUserPostsRequest is the body for POST /api/v1/douyin/user-post-videos.
type DouyinUserPostsRequest struct {
	URL       string `json:"url,omitempty"`
	SecUserID string `json:"sec_user_id,omitempty"`
	MaxCursor int64  `json:"max_cursor"`
	Count     int    `json:"count"`
	SortType  int    `json:"sort_type"`
}

// DouyinPostAuthor describes the author of a Douyin post.
type DouyinPostAuthor struct {
	UID      string `json:"uid"`
	SecUID   string `json:"sec_uid"`
	Nickname string `json:"nickname"`
}

// DouyinPostStats describes engagement metrics.
type DouyinPostStats struct {
	DiggCount    int64 `json:"digg_count"`
	CommentCount int64 `json:"comment_count"`
	ShareCount   int64 `json:"share_count"`
	PlayCount    int64 `json:"play_count"`
}

// DouyinUserPostVideo describes a single video item.
type DouyinUserPostVideo struct {
	AwemeID    string           `json:"aweme_id"`
	Desc       string           `json:"desc"`
	CreateTime int64            `json:"create_time"`
	ShareURL   string           `json:"share_url"`
	CoverURL   string           `json:"cover_url"`
	PlayURL    string           `json:"play_url"`
	Duration   int64            `json:"duration"`
	Author     DouyinPostAuthor `json:"author"`
	Stats      DouyinPostStats  `json:"stats"`
}

// DouyinUserPostsResponse wraps POST /api/v1/douyin/user-post-videos.
type DouyinUserPostsResponse struct {
	SecUserID string                `json:"sec_user_id"`
	MaxCursor int64                 `json:"max_cursor"`
	HasMore   bool                  `json:"has_more"`
	Count     int                   `json:"count"`
	SortType  int                   `json:"sort_type"`
	Videos    []DouyinUserPostVideo `json:"videos"`
	Cost      int64                 `json:"cost"`
}
