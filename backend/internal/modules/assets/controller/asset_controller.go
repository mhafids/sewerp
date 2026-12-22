package controller

import (
	"fmt"
	"io"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	"github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"purpose": {}, "mime_type": {}, "storage_provider": {},
		"sort_by": {}, "sort_dir": {},
	}
	allowedStreamQueries = map[string]struct{}{
		"token": {},
	}
)

// allowedImageMimeReason renders the accepted image MIME list from the shared enum.
func allowedImageMimeReason() string {
	values, _ := sharedmodel.EnumValues(sharedmodel.EnumMimeImage)
	return "only " + strings.Join(values, ", ") + " are allowed"
}

type AssetController struct {
	usecase   usecases.AssetUsecase
	connector model.AssetModelConnector
	validator sharedmodel.StrictValidator
	maxBytes  int64
}

func NewAssetController(
	usecase usecases.AssetUsecase,
	connector model.AssetModelConnector,
	validator sharedmodel.StrictValidator,
	maxBytes int64,
) AssetController {
	return AssetController{usecase: usecase, connector: connector, validator: validator, maxBytes: maxBytes}
}

func (ctl AssetController) CreateUploadKey(c *fiber.Ctx) error {
	var req model.CreateUploadKeyRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	req = req.Trim()
	if (entities.AssetPurpose(req.Purpose) == entities.PurposeShipmentReceipt || entities.AssetPurpose(req.Purpose) == entities.PurposePaymentProof) &&
		!sharedmodel.IsEnumValue(sharedmodel.EnumMimeImage, req.DeclaredMimeType) {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Mime Type",
			Status: fiber.StatusUnprocessableEntity, Detail: "Bukti pembayaran/resi hanya menerima format gambar (JPEG, PNG, WEBP).", Code: "VALIDATION_FAILED",
			InvalidParams: []sharedmodel.InvalidParam{{Name: "declared_mime_type", Reason: allowedImageMimeReason()}},
		})
	}
	uk, err := ctl.usecase.CreateUploadKey(c.UserContext(), entities.AssetPurpose(req.Purpose), req.FileName, req.DeclaredMimeType, *req.DeclaredSizeBytes)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.UploadKeyResponse]{
		Data: ctl.connector.ToUploadKeyResponse(uk),
	})
}

func (ctl AssetController) Upload(c *fiber.Ctx) error {
	ct := strings.ToLower(c.Get(fiber.HeaderContentType))
	if !strings.HasPrefix(ct, "multipart/form-data") {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/unsupported_media_type", Title: "Unsupported Media Type",
			Status: fiber.StatusUnsupportedMediaType, Detail: "Content-Type must be multipart/form-data.", Code: "UNSUPPORTED_MEDIA_TYPE",
		})
	}

	uploadKey := strings.TrimSpace(c.FormValue("upload_key"))
	purpose := strings.TrimSpace(c.FormValue("purpose"))
	if uploadKey == "" {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/upload_key_invalid", Title: "Upload Key Required",
			Status: fiber.StatusUnauthorized, Detail: "upload_key wajib disertakan.", Code: "UPLOAD_KEY_INVALID",
		})
	}
	switch entities.AssetPurpose(purpose) {
	case entities.PurposePriceListMockup, entities.PurposeDesign, entities.PurposePaymentProof, entities.PurposeQCDefect, entities.PurposeShipmentReceipt:
	default:
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Purpose",
			Status: fiber.StatusUnprocessableEntity, Detail: "purpose tidak valid.", Code: "VALIDATION_FAILED",
			InvalidParams: []sharedmodel.InvalidParam{{Name: "purpose", Reason: sharedmodel.EnumReason(model.EnumAssetPurpose)}},
		})
	}

	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "File Required",
			Status: fiber.StatusUnprocessableEntity, Detail: "Field multipart 'file' wajib disertakan.", Code: "VALIDATION_FAILED",
		})
	}
	if fh.Size <= 0 || fh.Size > ctl.maxBytes {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/file_upload_rejected", Title: "File Size Invalid",
			Status: fiber.StatusUnprocessableEntity, Detail: "Ukuran file harus antara 1 byte hingga 10 MB.", Code: "FILE_TOO_LARGE",
		})
	}

	f, err := fh.Open()
	if err != nil {
		return handleDomainError(c, err)
	}
	defer f.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(f, ctl.maxBytes+1))
	if err != nil {
		return handleDomainError(c, err)
	}
	if int64(len(rawBytes)) > ctl.maxBytes {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/file_upload_rejected", Title: "File Too Large",
			Status: fiber.StatusUnprocessableEntity, Detail: "Ukuran file melebihi batas maksimal 10 MB.", Code: "FILE_TOO_LARGE",
		})
	}

	asset, err := ctl.usecase.UploadAsset(c.UserContext(), uploadKey, entities.AssetPurpose(purpose), fh.Filename, rawBytes)
	if err != nil {
		return handleDomainError(c, err)
	}

	var viewURL, dlURL string
	if viewLink, err := ctl.usecase.CreateAccessLink(c.UserContext(), asset.ID, entities.ActionView, 0, 0); err == nil {
		viewURL = ctl.connector.ToAccessLinkResponse(viewLink).URL
	}
	if dlLink, err := ctl.usecase.CreateAccessLink(c.UserContext(), asset.ID, entities.ActionDownload, 0, 0); err == nil {
		dlURL = ctl.connector.ToAccessLinkResponse(dlLink).URL
	}

	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.AssetResponse]{
		Data: ctl.connector.ToAssetResponse(asset, viewURL, dlURL),
	})
}

func (ctl AssetController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.AssetListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
		})
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, meta, err := ctl.usecase.ListAssets(c.UserContext(), ctl.connector.ToListFilter(q))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToListResponse(items, meta))
}

func (ctl AssetController) Detail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	asset, err := ctl.usecase.GetAssetDetail(c.UserContext(), id)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.AssetResponse]{
		Data: ctl.connector.ToAssetResponse(asset, "", ""),
	})
}

func (ctl AssetController) CreateAccessLink(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	var req model.CreateAccessLinkRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	link, err := ctl.usecase.CreateAccessLink(c.UserContext(), id, entities.AccessAction(req.Action), req.TTLSeconds, req.AccessWindowSeconds)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.AssetAccessLinkResponse]{
		Data: ctl.connector.ToAccessLinkResponse(link),
	})
}

func (ctl AssetController) View(c *fiber.Ctx) error {
	return ctl.serveAsset(c, entities.ActionView, "inline")
}

func (ctl AssetController) Download(c *fiber.Ctx) error {
	return ctl.serveAsset(c, entities.ActionDownload, "attachment")
}

func (ctl AssetController) serveAsset(c *fiber.Ctx, action entities.AccessAction, disposition string) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedStreamQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	token := strings.TrimSpace(c.Query("token"))
	res, err := ctl.usecase.OpenAssetWithToken(c.UserContext(), id, token, action)
	if err != nil {
		return handleDomainError(c, err)
	}

	c.Set(fiber.HeaderContentType, res.Asset.MimeType)
	c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`%s; filename="%s"`, disposition, res.Asset.FileName))
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Security-Policy", "sandbox")
	c.Set("X-Asset-Checksum-Sha256", res.Asset.SHA256Checksum)
	c.Set("ETag", fmt.Sprintf(`"%s"`, res.Asset.SHA256Checksum))
	c.Set(fiber.HeaderCacheControl, "no-store, no-cache, must-revalidate, private")
	return c.Status(fiber.StatusOK).Send(res.Data)
}

func (ctl AssetController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	if err := ctl.usecase.DeleteAsset(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{
		Data: map[string]string{"id": id.String()},
	})
}

func invalidIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Asset ID",
		Status: fiber.StatusUnprocessableEntity, Detail: "Asset ID must be a valid UUIDv7.", Code: "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{Name: "id", Reason: "must be a valid UUIDv7"}},
	})
}

func handleDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Asset Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Data asset tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
		Extras: []sharedmodel.ProblemMapper{
			sharedmodel.OnError(entities.ErrUploadKeyInvalid, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/upload_key_invalid",
				Title:  "Upload Key Invalid",
				Status: fiber.StatusUnauthorized,
				Detail: "Upload key tidak valid, sudah digunakan, atau telah kedaluwarsa.",
				Code:   "UPLOAD_KEY_INVALID",
			}),
			sharedmodel.OnError(entities.ErrMetadataSpoofed, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/file_metadata_spoofed",
				Title:  "File Metadata Mismatch",
				Status: fiber.StatusUnprocessableEntity,
				Detail: err.Error(),
				Code:   "FILE_METADATA_SPOOFED",
			}),
			sharedmodel.OnError(entities.ErrAccessLinkActionMismatch, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/access_link_action_mismatch",
				Title:  "Access Link Action Mismatch",
				Status: fiber.StatusForbidden,
				Detail: "Token link tidak diizinkan untuk operasi ini.",
				Code:   "ASSET_LINK_ACTION_MISMATCH",
			}),
			sharedmodel.OnError(entities.ErrAccessLinkExpired, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/access_link_expired",
				Title:  "Asset Link Expired",
				Status: fiber.StatusGone,
				Detail: "Batas waktu akses atau unduhan link asset telah berakhir.",
				Code:   "ASSET_LINK_EXPIRED",
			}),
			sharedmodel.OnError(entities.ErrChecksumMismatch, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/checksum_mismatch",
				Title:  "Asset Integrity Error",
				Status: fiber.StatusInternalServerError,
				Detail: "Verifikasi checksum SHA-256 asset gagal.",
				Code:   "CHECKSUM_MISMATCH",
			}),
		},
	})
}
