package app

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"ai-med/backend/internal/ai"
	"ai-med/backend/internal/analytics"
	"ai-med/backend/internal/docparse"
	"ai-med/backend/internal/httpx"
)

const maxUploadBytes = 20 << 20 // 20 МБ

type documentJSON struct {
	ID         int       `json:"id"`
	Filename   string    `json:"filename"`
	Mime       string    `json:"mime"`
	Status     string    `json:"status"`
	LabName    string    `json:"lab_name"`
	TestDate   string    `json:"test_date"`
	UploadedAt time.Time `json:"uploaded_at"`
}

func (a *App) scanDocument(sc interface {
	Scan(...any) error
}) (documentJSON, error) {
	var d documentJSON
	var labName *string
	var testDate *time.Time
	err := sc.Scan(&d.ID, &d.Filename, &d.Mime, &d.Status, &labName, &testDate, &d.UploadedAt)
	if labName != nil {
		d.LabName = *labName
	}
	if testDate != nil {
		d.TestDate = testDate.Format("2006-01-02")
	}
	return d, err
}

const documentColumns = `id, filename, COALESCE(mime,''), status, lab_name, test_date, uploaded_at`

func (a *App) listDocuments(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT `+documentColumns+`, stored_path FROM lab_documents
		 WHERE user_id=$1 ORDER BY uploaded_at DESC`, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось загрузить документы")
		return
	}
	defer rows.Close()

	items := make([]documentJSON, 0)
	for rows.Next() {
		var d documentJSON
		var labName *string
		var testDate *time.Time
		var storedPath string
		if err := rows.Scan(&d.ID, &d.Filename, &d.Mime, &d.Status, &labName, &testDate, &d.UploadedAt, &storedPath); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "Ошибка чтения данных")
			return
		}
		if labName != nil {
			d.LabName = *labName
		}
		if testDate != nil {
			d.TestDate = testDate.Format("2006-01-02")
		}
		items = append(items, d)
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (a *App) getDocument(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	row := a.db.Pool.QueryRow(r.Context(),
		`SELECT `+documentColumns+` FROM lab_documents WHERE id=$1 AND user_id=$2`, did, id)
	d, err := a.scanDocument(row)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "Документ не найден")
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (a *App) getDocumentStatus(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	var status string
	err := a.db.Pool.QueryRow(r.Context(),
		`SELECT status FROM lab_documents WHERE id=$1 AND user_id=$2`, did, id).Scan(&status)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "Документ не найден")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": status})
}

func (a *App) getDocumentFile(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	var storedPath, mime, filename string
	err := a.db.Pool.QueryRow(r.Context(),
		`SELECT stored_path, COALESCE(mime,'application/octet-stream'), filename
		 FROM lab_documents WHERE id=$1 AND user_id=$2`, did, id).
		Scan(&storedPath, &mime, &filename)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "Документ не найден")
		return
	}
	rc, err := a.store.Open(storedPath)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "Файл недоступен")
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", "inline; filename=\""+filename+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (a *App) deleteDocument(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	var storedPath string
	err := a.db.Pool.QueryRow(r.Context(),
		`SELECT stored_path FROM lab_documents WHERE id=$1 AND user_id=$2`, did, id).Scan(&storedPath)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "Документ не найден")
		return
	}
	if _, err := a.db.Pool.Exec(r.Context(),
		`DELETE FROM lab_indicators WHERE document_id=$1 AND user_id=$2`, did, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось удалить показатели")
		return
	}
	if _, err := a.db.Pool.Exec(r.Context(),
		`DELETE FROM lab_documents WHERE id=$1 AND user_id=$2`, did, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось удалить документ")
		return
	}
	_ = a.store.Delete(storedPath)
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// createDocument — загрузка FR5 и извлечение FR6
func (a *App) createDocument(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Файл слишком большой или повреждён (макс. 20 МБ)")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Файл не передан")
		return
	}
	defer file.Close()

	format, ok := docparse.Detect(header.Filename)
	if !ok {
		httpx.Error(w, http.StatusBadRequest,
			"Неподдерживаемый формат. Разрешены: "+strings.Join(docparse.SupportedExtensions(), ", "))
		return
	}

	// Read once so the actual content can be checked before it reaches storage
	// or an external OCR provider. ParseMultipartForm enforces the upload limit.
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil || len(data) > maxUploadBytes {
		httpx.Error(w, http.StatusBadRequest, "Файл слишком большой или повреждён (макс. 20 МБ)")
		return
	}
	format, ok = docparse.DetectBytes(header.Filename, data)
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Содержимое файла не соответствует указанному формату")
		return
	}

	storedPath, err := a.store.Save(id, header.Filename, bytes.NewReader(data))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось сохранить файл")
		return
	}

	var docID int
	if err := a.db.Pool.QueryRow(r.Context(),
		`INSERT INTO lab_documents (user_id, filename, stored_path, mime, status)
		 VALUES ($1,$2,$3,$4,'processing') RETURNING id`,
		id, header.Filename, storedPath, format.MIME).Scan(&docID); err != nil {
		_ = a.store.Delete(storedPath)
		httpx.Error(w, http.StatusInternalServerError, "Не удалось создать документ")
		return
	}

	_ = analytics.Track(r.Context(), a.db.Pool, id, analytics.EventDocumentUploaded,
		map[string]any{"mime": format.MIME, "source": "upload"})

	// Ответ отдаём сразу: распознавание идёт в фоне с бюджетом OCR_TIMEOUT_SECONDS.
	// Это выполняет FR5 (статусы) и NFR1 (≤20 с), не держа HTTP-запрос.
	go a.processDocument(id, docID, storedPath, header.Filename, format)

	httpx.JSON(w, http.StatusAccepted, map[string]any{
		"document":   a.mustGetDocument(r.Context(), id, docID),
		"indicators": []any{},
	})
}

// processDocument распознаёт документ в фоне и сохраняет показатели.
func (a *App) processDocument(userID, docID int, storedPath, filename string, format docparse.Format) {
	timeout := a.cfg.OCRTimeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fail := func(reason string) {
		log.Printf("ocr document=%d user=%d failed: %s", docID, userID, reason)
		writeCtx, writeCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer writeCancel()
		a.markFailed(writeCtx, docID, userID)
	}

	rc, err := a.store.Open(storedPath)
	if err != nil {
		fail("open stored file: " + err.Error())
		return
	}
	raw, err := io.ReadAll(io.LimitReader(rc, maxUploadBytes+1))
	_ = rc.Close()
	if err != nil {
		fail("read stored file: " + err.Error())
		return
	}
	if len(raw) > maxUploadBytes {
		fail("stored file exceeds limit")
		return
	}

	var content ai.Content
	switch {
	case format.Text:
		text, err := docparse.DocxTextBytes(raw)
		if err != nil {
			fail("docx: " + err.Error())
			return
		}
		content = ai.Content{Text: text, Filename: filename}
	case format.MIME == "application/pdf":
		// GigaChat принимает изображения страниц, поэтому PDF растеризуется.
		pages, err := docparse.RasterizePDFWithOptions(raw, docparse.RasterizeOptions{
			DPI: a.cfg.PDFRasterDPI,
		})
		if err != nil {
			fail("pdf: " + err.Error())
			return
		}
		imgs := make([]ai.ImagePart, 0, len(pages))
		for _, page := range pages {
			imgs = append(imgs, ai.ImagePart{Data: page.Data, MIME: page.MIME})
		}
		content = ai.Content{Images: imgs, Filename: filename}
	default:
		content = ai.Content{FileBytes: raw, MIME: format.MIME, Filename: filename}
	}

	result, err := a.ai.Extract(ctx, content)
	if err != nil {
		fail("extract: " + err.Error())
		return
	}
	result = ai.ApplyExtractionGuardrails(result)

	// Запись не должна зависеть от дедлайна распознавания.
	writeCtx, writeCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer writeCancel()

	docTestDate := parseDateOrNil(result.TestDate)
	for _, ind := range result.Indicators {
		testDate := parseDateOrNil(ind.TestDate)
		if testDate == nil {
			testDate = docTestDate
		}
		if _, err := a.db.Pool.Exec(writeCtx,
			`INSERT INTO lab_indicators
			   (user_id, document_id, code, name, value, unit, reference_range,
			    test_date, source, verification_status, confidence)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'ocr','needs_review',$9)`,
			userID, docID, ind.Code, ind.Name, ind.Value, ind.Unit,
			nullableStr(ind.ReferenceRange),
			testDate, ind.Confidence); err != nil {
			log.Printf("ocr document=%d insert indicator: %v", docID, err)
		}
	}

	status := "failed"
	if len(result.Indicators) > 0 {
		status = "needs_review"
	}
	if _, err := a.db.Pool.Exec(writeCtx,
		`UPDATE lab_documents SET status=$1, lab_name=$2, test_date=$3 WHERE id=$4 AND user_id=$5`,
		status, nullableStr(result.LabName), docTestDate, docID, userID); err != nil {
		log.Printf("ocr document=%d update status: %v", docID, err)
		return
	}
	log.Printf("ocr document=%d user=%d status=%s indicators=%d", docID, userID, status, len(result.Indicators))
}

// RecoverProcessingDocuments помечает зависшие после перезапуска документы
// как failed: в MVP фоновая обработка живёт только в процессе сервера.
func (a *App) RecoverProcessingDocuments(ctx context.Context) (int64, error) {
	tag, err := a.db.Pool.Exec(ctx,
		`UPDATE lab_documents SET status='failed' WHERE status='processing'`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func nullableStr(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

func parseDateOrNil(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t
	}
	// формат дд.мм.гггг
	if t, err := time.Parse("02.01.2006", s); err == nil {
		return t
	}
	return nil
}

func (a *App) markFailed(ctx context.Context, docID, userID int) {
	_, _ = a.db.Pool.Exec(ctx,
		`UPDATE lab_documents SET status='failed' WHERE id=$1 AND user_id=$2`, docID, userID)
}

func (a *App) mustGetDocument(ctx context.Context, userID, docID int) documentJSON {
	row := a.db.Pool.QueryRow(ctx,
		`SELECT `+documentColumns+` FROM lab_documents WHERE id=$1 AND user_id=$2`, docID, userID)
	d, _ := a.scanDocument(row)
	return d
}

// --- FR6/FR7: показатели ---

func (a *App) listIndicatorsForDoc(ctx context.Context, userID, docID int) []map[string]any {
	rows, err := a.db.Pool.Query(ctx,
		`SELECT id, COALESCE(code,''), name, COALESCE(value,''), COALESCE(unit,''),
		        COALESCE(reference_range,''), test_date, source, verification_status,
		        confidence, updated_at
		 FROM lab_indicators WHERE user_id=$1 AND document_id=$2
		 ORDER BY id ASC`, userID, docID)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	return scanIndicatorRows(rows)
}

func scanIndicatorRows(rows interface {
	Next() bool
	Scan(...any) error
}) []map[string]any {
	items := make([]map[string]any, 0)
	for rows.Next() {
		var iid int
		var code, name, value, unit, ref, source, status string
		var testDate *time.Time
		var confidence *float64
		var updated time.Time
		if err := rows.Scan(&iid, &code, &name, &value, &unit, &ref, &testDate,
			&source, &status, &confidence, &updated); err != nil {
			continue
		}
		var dateStr any
		if testDate != nil {
			dateStr = testDate.Format("2006-01-02")
		}
		items = append(items, map[string]any{
			"id": iid, "code": code, "name": name, "value": value, "unit": unit,
			"reference_range": ref, "test_date": dateStr, "source": source,
			"verification_status": status, "confidence": confidence, "updated_at": updated,
		})
	}
	return items
}

func (a *App) listDocumentIndicators(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	httpx.JSON(w, http.StatusOK, a.listIndicatorsForDoc(r.Context(), id, did))
}

func (a *App) confirmAllIndicators(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	did, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	tag, err := a.db.Pool.Exec(r.Context(),
		`UPDATE lab_indicators SET verification_status='confirmed', updated_at=CURRENT_TIMESTAMP
		 WHERE document_id=$1 AND user_id=$2`, did, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось подтвердить показатели")
		return
	}
	_, _ = a.db.Pool.Exec(r.Context(),
		`UPDATE lab_documents SET status='saved' WHERE id=$1 AND user_id=$2`, did, id)
	_ = analytics.Track(r.Context(), a.db.Pool, id, analytics.EventIndicatorsConfirmed,
		map[string]any{"count": int(tag.RowsAffected())})
	httpx.JSON(w, http.StatusOK, map[string]any{"confirmed": tag.RowsAffected()})
}

type indicatorIn struct {
	Name           *string `json:"name"`
	Value          *string `json:"value"`
	Unit           *string `json:"unit"`
	ReferenceRange *string `json:"reference_range"`
	TestDate       *string `json:"test_date"`
}

func (a *App) updateIndicator(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	iid, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	var in indicatorIn
	if !decode(w, r, &in) {
		return
	}

	var name, value any
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			httpx.Error(w, http.StatusBadRequest, "Название показателя не может быть пустым")
			return
		}
	}
	if in.Value != nil {
		value = strings.TrimSpace(*in.Value)
		if value == "" {
			httpx.Error(w, http.StatusBadRequest, "Значение показателя не может быть пустым")
			return
		}
	}

	// Пустая строка в необязательных полях означает очистку (NULL),
	// а не «оставить как было»: иначе пользователь не может удалить
	// единицу, референс или дату, ошибочно распознанные из бланка.
	var unit, ref any
	if in.Unit != nil {
		unit = nullableStr(*in.Unit)
	}
	if in.ReferenceRange != nil {
		ref = nullableStr(*in.ReferenceRange)
	}
	var testDate any
	if in.TestDate != nil {
		raw := strings.TrimSpace(*in.TestDate)
		if raw != "" {
			testDate = parseDateOrNil(raw)
			if testDate == nil {
				httpx.Error(w, http.StatusBadRequest, "Некорректная дата анализа")
				return
			}
		}
	}

	tag, err := a.db.Pool.Exec(r.Context(),
		`UPDATE lab_indicators SET
		    name = CASE WHEN $1::boolean THEN $2::varchar ELSE name END,
		    value = CASE WHEN $3::boolean THEN $4::varchar ELSE value END,
		    unit = CASE WHEN $5::boolean THEN $6::varchar ELSE unit END,
		    reference_range = CASE WHEN $7::boolean THEN $8::varchar ELSE reference_range END,
		    test_date = CASE WHEN $9::boolean THEN $10::date ELSE test_date END,
		    updated_at = CURRENT_TIMESTAMP
		 WHERE id=$11 AND user_id=$12`,
		in.Name != nil, name,
		in.Value != nil, value,
		in.Unit != nil, unit,
		in.ReferenceRange != nil, ref,
		in.TestDate != nil, testDate,
		iid, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось обновить показатель")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "Показатель не найден")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) deleteIndicator(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	iid, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	tag, err := a.db.Pool.Exec(r.Context(),
		`DELETE FROM lab_indicators WHERE id=$1 AND user_id=$2`, iid, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось удалить показатель")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "Показатель не найден")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) setIndicatorStatus(w http.ResponseWriter, r *http.Request, status string) {
	id := userIDFrom(r)
	iid, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	tag, err := a.db.Pool.Exec(r.Context(),
		`UPDATE lab_indicators SET verification_status=$1, updated_at=CURRENT_TIMESTAMP
		 WHERE id=$2 AND user_id=$3`, status, iid, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось изменить статус")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "Показатель не найден")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"verification_status": status})
}

func (a *App) confirmIndicator(w http.ResponseWriter, r *http.Request) {
	a.setIndicatorStatus(w, r, "confirmed")
}

func (a *App) needsReviewIndicator(w http.ResponseWriter, r *http.Request) {
	a.setIndicatorStatus(w, r, "needs_review")
}
