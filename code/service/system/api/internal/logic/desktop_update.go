package logic

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

var (
	ErrDesktopRequest     = errors.New("桌面端更新请求无效")
	ErrDesktopTarget      = errors.New("发布目标或设备不存在")
	desktopVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)
)

type DesktopUpdateLogic struct {
	PG *gorm.DB
}

type DesktopReleaseRow struct {
	models.DesktopUpdateRelease
	CustomerCount    int64 `json:"customer_count"`
	PendingCount     int64 `json:"pending_count"`
	WaitingIdleCount int64 `json:"waiting_idle_count"`
	DownloadingCount int64 `json:"downloading_count"`
	InstallingCount  int64 `json:"installing_count"`
	UpdatedCount     int64 `json:"updated_count"`
	FailedCount      int64 `json:"failed_count"`
}

type DesktopDeviceRow struct {
	models.DesktopUpdateDevice
	CustomerName string     `json:"customer_name"`
	State        string     `json:"state"`
	Reason       string     `json:"reason"`
	ReportedAt   *time.Time `json:"reported_at"`
}

func supportedDesktop(platform, arch string) bool {
	return platform == "windows" && arch == "x64"
}

func isDesktopVersion(version string) bool {
	return desktopVersionPattern.MatchString(version)
}

// RegisterDevice 为一台设备签发凭据。数据库仅保留摘要。
func (l DesktopUpdateLogic) RegisterDevice(req types.DesktopDeviceRequest) (models.DesktopUpdateDevice, string, error) {
	device := models.DesktopUpdateDevice{
		ID: uuid.NewString(), CustomerID: req.CustomerID, Name: strings.TrimSpace(req.Name),
		Platform: req.Platform, Arch: req.Arch,
	}
	if device.Name == "" || !supportedDesktop(req.Platform, req.Arch) {
		return device, "", ErrDesktopRequest
	}
	var customerCount int64
	if err := l.PG.Model(&models.Customer{}).Where("customer_id = ?", req.CustomerID).Count(&customerCount).Error; err != nil {
		return device, "", err
	}
	if customerCount == 0 {
		return device, "", ErrDesktopTarget
	}
	token, hash, err := createDesktopToken()
	if err != nil {
		return device, "", err
	}
	device.TokenHash = hash
	if err := l.PG.Create(&device).Error; err != nil {
		return device, "", err
	}
	return device, token, nil
}

func createDesktopToken() (string, []byte, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", nil, err
	}
	hash := sha256.Sum256(secret[:])
	return base64.RawURLEncoding.EncodeToString(secret[:]), hash[:], nil
}

// RotateDeviceToken 立即使旧设备凭据失效。
func (l DesktopUpdateLogic) RotateDeviceToken(id string) (string, error) {
	token, hash, err := createDesktopToken()
	if err != nil {
		return "", err
	}
	result := l.PG.Model(&models.DesktopUpdateDevice{}).Where("id = ?", id).Update("token_hash", hash)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		return "", ErrDesktopTarget
	}
	return token, nil
}

func (l DesktopUpdateLogic) Authenticate(token string) (models.DesktopUpdateDevice, error) {
	var device models.DesktopUpdateDevice
	if len(token) != 43 {
		return device, ErrDesktopTarget
	}
	secret, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(secret) != 32 {
		return device, ErrDesktopTarget
	}
	hash := sha256.Sum256(secret)
	err = l.PG.Where("token_hash = ?", hash[:]).Take(&device).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrDesktopTarget
	}
	return device, err
}

func (l DesktopUpdateLogic) Releases(page types.DesktopPageRequest) ([]DesktopReleaseRow, int64, error) {
	rows := make([]DesktopReleaseRow, 0)
	var total int64
	q := l.PG.Model(&models.DesktopUpdateRelease{})
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	pageQuery := q.Order("created_at DESC, id DESC").Offset((page.Page - 1) * page.PageSize).Limit(page.PageSize)
	err := l.PG.Table("(?) AS r", pageQuery).
		Select("r.*, stats.*, (SELECT count(*) FROM " + dbtable.Postgres(models.DesktopUpdateTarget{}.TableName()) + " t WHERE t.release_id = r.id) AS customer_count").
		Joins(`CROSS JOIN LATERAL (
			SELECT
				count(*) FILTER (WHERE COALESCE(s.state, 'pending') = 'pending') AS pending_count,
				count(*) FILTER (WHERE s.state = 'waiting_idle') AS waiting_idle_count,
				count(*) FILTER (WHERE s.state = 'downloading') AS downloading_count,
				count(*) FILTER (WHERE s.state = 'installing') AS installing_count,
				count(*) FILTER (WHERE s.state = 'updated') AS updated_count,
				count(*) FILTER (WHERE s.state = 'failed') AS failed_count
			FROM ` + dbtable.Postgres(models.DesktopUpdateTarget{}.TableName()) + ` t
			JOIN ` + dbtable.Postgres(models.Customer{}.TableName()) + ` c ON c.customer_id = t.customer_id AND c.deleted_at IS NULL
			JOIN ` + dbtable.Postgres(models.DesktopUpdateDevice{}.TableName()) + ` d ON d.customer_id = t.customer_id AND d.platform = r.platform AND d.arch = r.arch
			LEFT JOIN desktop_update_report s ON s.release_id = r.id AND s.device_id = d.id
			WHERE t.release_id = r.id
		) stats`).
		Order("r.created_at DESC, r.id DESC").Scan(&rows).Error
	return rows, total, err
}

// Devices 列出登记设备。指定发布时，只显示该发布的目标客户与平台。
func (l DesktopUpdateLogic) Devices(page types.DesktopPageRequest, releaseID string) ([]DesktopDeviceRow, int64, error) {
	rows := make([]DesktopDeviceRow, 0)
	var total int64
	q := l.PG.Table(dbtable.Postgres(models.DesktopUpdateDevice{}.TableName()) + " AS d").Joins("JOIN " + dbtable.Postgres(models.Customer{}.TableName()) + " c ON c.customer_id = d.customer_id AND c.deleted_at IS NULL")
	if page.CustomerID != "" {
		q = q.Where("d.customer_id = ?", page.CustomerID)
	}
	fields := "d.*, c.name AS customer_name"
	if releaseID != "" {
		q = q.Joins("JOIN "+dbtable.Postgres(models.DesktopUpdateTarget{}.TableName())+" t ON t.customer_id = d.customer_id").
			Joins("JOIN "+dbtable.Postgres(models.DesktopUpdateRelease{}.TableName())+" r ON r.id = t.release_id AND r.platform = d.platform AND r.arch = d.arch").
			Joins("LEFT JOIN desktop_update_report s ON s.release_id = r.id AND s.device_id = d.id").
			Where("r.id = ?", releaseID)
		fields += `, COALESCE(s.state, 'pending') AS state, s.reason, s.reported_at`
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Select(fields).Order("d.created_at DESC, d.id DESC").
		Offset((page.Page - 1) * page.PageSize).Limit(page.PageSize).Scan(&rows).Error
	return rows, total, err
}

func (l DesktopUpdateLogic) eligible(device models.DesktopUpdateDevice, now time.Time) *gorm.DB {
	return l.PG.Table(dbtable.Postgres(models.DesktopUpdateRelease{}.TableName())+" AS r").Select("r.*").
		Joins("JOIN "+dbtable.Postgres(models.DesktopUpdateTarget{}.TableName())+" t ON t.release_id = r.id").
		Joins("JOIN "+dbtable.Postgres(models.Customer{}.TableName())+" c ON c.customer_id = t.customer_id AND c.deleted_at IS NULL").
		Where("t.customer_id = ? AND r.platform = ? AND r.arch = ? AND r.effective_at <= ?",
			device.CustomerID, device.Platform, device.Arch, now)
}

// Poll 以服务端时间选择已生效的最高版本，并记录设备实际运行的版本。
func (l DesktopUpdateLogic) Poll(device models.DesktopUpdateDevice, req types.DesktopPollRequest) (*models.DesktopUpdateRelease, error) {
	if device.Platform != req.Platform || device.Arch != req.Arch || !isDesktopVersion(req.Version) {
		return nil, ErrDesktopRequest
	}
	now := time.Now()
	var release models.DesktopUpdateRelease
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&device).Updates(map[string]any{"current_version": req.Version, "last_seen_at": now}).Error; err != nil {
			return err
		}
		current := DesktopUpdateLogic{PG: tx}.eligible(device, now)
		var installed []models.DesktopUpdateRelease
		if err := current.Where("r.version = ?", req.Version).Find(&installed).Error; err != nil {
			return err
		}
		for _, item := range installed {
			if err := writeDesktopReport(tx, device.ID, item.ID, "updated", "", now); err != nil {
				return err
			}
		}
		err := DesktopUpdateLogic{PG: tx}.eligible(device, now).
			Where("string_to_array(r.version, '.')::int[] > string_to_array(?, '.')::int[]", req.Version).
			Order("string_to_array(r.version, '.')::int[] DESC, r.effective_at DESC, r.id DESC").Take(&release).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	})
	if err != nil || release.ID == "" {
		return nil, err
	}
	return &release, nil
}

func writeDesktopReport(db *gorm.DB, deviceID, releaseID, state, reason string, now time.Time) error {
	return db.Exec(`INSERT INTO desktop_update_report (release_id, device_id, state, reason, reported_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (release_id, device_id) DO UPDATE
		SET state = EXCLUDED.state, reason = EXCLUDED.reason, reported_at = EXCLUDED.reported_at
		WHERE desktop_update_report.state <> 'updated'`, releaseID, deviceID, state, reason, now).Error
}

func (l DesktopUpdateLogic) Report(device models.DesktopUpdateDevice, req types.DesktopReportRequest) error {
	now := time.Now()
	var release models.DesktopUpdateRelease
	if err := l.eligible(device, now).Where("r.id = ?", req.ReleaseID).Take(&release).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDesktopTarget
		}
		return err
	}
	return writeDesktopReport(l.PG, device.ID, release.ID, req.State, req.Reason, now)
}

// AssetRelease 返回可供当前客户下载的发布。旧版本的 blockmap 同样按客户授权。
func (l DesktopUpdateLogic) AssetRelease(device models.DesktopUpdateDevice, id, asset string) (models.DesktopUpdateRelease, error) {
	var release models.DesktopUpdateRelease
	if err := l.eligible(device, time.Now()).Where("r.id = ?", id).Take(&release).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return release, ErrDesktopTarget
		}
		return release, err
	}
	if asset == "latest.yml" || asset == release.Installer || asset == release.Installer+".blockmap" {
		return release, nil
	}
	if strings.HasSuffix(asset, ".exe.blockmap") {
		err := l.eligible(device, time.Now()).Where("r.installer = ?", strings.TrimSuffix(asset, ".blockmap")).
			Order("r.effective_at DESC, r.id DESC").Take(&release).Error
		if err == nil {
			return release, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return release, err
		}
	}
	return release, ErrDesktopTarget
}

// ValidateReleaseTargets 拦截未登记对应平台和架构设备的客户。
func (l DesktopUpdateLogic) ValidateReleaseTargets(req types.DesktopReleaseTargets) error {
	if !supportedDesktop(req.Platform, req.Arch) || len(req.CustomerIDs) == 0 {
		return ErrDesktopRequest
	}
	var customers []struct {
		CustomerID string
		Name       string
		HasDevice  bool
	}
	err := l.PG.Model(&models.Customer{}).
		Select(dbtable.Postgres(models.Customer{}.TableName())+`.customer_id, `+dbtable.Postgres(models.Customer{}.TableName())+`.name,
			EXISTS (SELECT 1 FROM `+dbtable.Postgres(models.DesktopUpdateDevice{}.TableName())+` d WHERE d.customer_id = `+dbtable.Postgres(models.Customer{}.TableName())+`.customer_id
				AND d.platform = ? AND d.arch = ?) AS has_device`, req.Platform, req.Arch).
		Where(dbtable.Postgres(models.Customer{}.TableName())+".customer_id IN ?", req.CustomerIDs).Order(dbtable.Postgres(models.Customer{}.TableName()) + ".customer_id").Find(&customers).Error
	if err != nil {
		return err
	}
	if len(customers) != len(req.CustomerIDs) {
		return fmt.Errorf("%w：目标客户不存在或重复", ErrDesktopRequest)
	}
	var missing []string
	for _, customer := range customers {
		if !customer.HasDevice {
			missing = append(missing, fmt.Sprintf("%s（%s）", customer.Name, customer.CustomerID))
		}
	}
	if len(missing) != 0 {
		return fmt.Errorf("%w：以下客户尚未登记对应平台的设备，请先登记：%s", ErrDesktopRequest, strings.Join(missing, "、"))
	}
	return nil
}

func (l DesktopUpdateLogic) saveRelease(release models.DesktopUpdateRelease, targets types.DesktopReleaseTargets) error {
	return l.PG.Transaction(func(tx *gorm.DB) error {
		key := release.Platform + "/" + release.Arch + "/" + release.Version
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", key).Error; err != nil {
			return err
		}
		var conflicts int64
		if err := tx.Model(&models.DesktopUpdateRelease{}).
			Where("platform = ? AND arch = ? AND version = ? AND sha512 <> ?", release.Platform, release.Arch, release.Version, release.SHA512).
			Count(&conflicts).Error; err != nil {
			return err
		}
		if conflicts > 0 {
			return fmt.Errorf("%w：同一平台版本已经发布了不同的安装包，请提高版本号", ErrDesktopRequest)
		}
		validation := DesktopUpdateLogic{PG: tx.Clauses(clause.Locking{Strength: "SHARE"})}
		if err := validation.ValidateReleaseTargets(targets); err != nil {
			return err
		}
		if err := tx.Create(&release).Error; err != nil {
			return err
		}
		rows := make([]models.DesktopUpdateTarget, 0, len(targets.CustomerIDs))
		for _, customerID := range targets.CustomerIDs {
			rows = append(rows, models.DesktopUpdateTarget{ReleaseID: release.ID, CustomerID: customerID})
		}
		return tx.Create(&rows).Error
	})
}
