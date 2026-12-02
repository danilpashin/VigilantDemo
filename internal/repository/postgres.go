package repository

import (
	"context"
	"database/sql"

	"vigilant/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *Repository) ListUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Find(&users).Error
	return users, err
}

func (r *Repository) GetUser(ctx context.Context, id int) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetUserRoleName(ctx context.Context, id int) (string, error) {
	var roleName string
	err := r.db.WithContext(ctx).
		Table("roles").
		Select("roles.name").
		Joins("JOIN users ON users.role_id = roles.id").
		Where("users.id = ?", id).
		Scan(&roleName).Error
	if err != nil {
		return "", err
	}
	if roleName == "" {
		return "", gorm.ErrRecordNotFound
	}
	return roleName, nil
}

func (r *Repository) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("login = ?", login).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) UpdateUser(ctx context.Context, id int, user *models.User) error {
	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":          user.Name,
		"login":         user.Login,
		"password_hash": user.PasswordHash,
		"role_id":       user.RoleID,
		"updated_at":    gorm.Expr("now()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) UpdateOwnProfile(ctx context.Context, id int, profile *models.User, passwordHash *string) error {
	updates := map[string]any{
		"name":       profile.Name,
		"login":      profile.Login,
		"updated_at": gorm.Expr("now()"),
	}
	if passwordHash != nil {
		updates["password_hash"] = *passwordHash
	}
	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&models.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) CreateAuditLog(ctx context.Context, auditLog *models.AuditLog) error {
	return r.db.WithContext(ctx).Create(auditLog).Error
}

func (r *Repository) ListAuditLogs(ctx context.Context) ([]models.AuditLog, error) {
	var auditLogs []models.AuditLog
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&auditLogs).Error
	return auditLogs, err
}

func (r *Repository) CreateRuleset(ctx context.Context, ruleset *models.Ruleset) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Ruleset{}).
			Where("activated_at IS NOT NULL AND deactivated_at IS NULL").
			Update("deactivated_at", ruleset.ActivatedAt).Error; err != nil {
			return err
		}
		return tx.Create(ruleset).Error
	})
}

func (r *Repository) ListRulesets(ctx context.Context) ([]models.Ruleset, error) {
	var rulesets []models.Ruleset
	err := r.db.WithContext(ctx).Order("version DESC").Find(&rulesets).Error
	return rulesets, err
}

func (r *Repository) GetActiveRuleset(ctx context.Context) (*models.Ruleset, error) {
	var ruleset models.Ruleset
	if err := r.db.WithContext(ctx).
		Where("activated_at IS NOT NULL AND deactivated_at IS NULL").
		Order("version DESC").First(&ruleset).Error; err != nil {
		return nil, err
	}
	return &ruleset, nil
}

func (r *Repository) GetDashboardSummary(ctx context.Context) (*models.DashboardSummary, error) {
	var counts struct {
		CustomersTotal       int64
		ActionsToday         int64
		ActiveRulesetVersion sql.NullInt64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM customers) AS customers_total,
			(SELECT COUNT(*) FROM audit_logs
				WHERE created_at >= date_trunc('day', now())
				  AND created_at < date_trunc('day', now()) + INTERVAL '1 day') AS actions_today,
			(SELECT version FROM rulesets
				WHERE activated_at IS NOT NULL AND deactivated_at IS NULL
				ORDER BY version DESC LIMIT 1) AS active_ruleset_version
	`).Scan(&counts).Error
	if err != nil {
		return nil, err
	}

	summary := &models.DashboardSummary{
		CustomersTotal: counts.CustomersTotal,
		ActionsToday:   counts.ActionsToday,
	}
	if counts.ActiveRulesetVersion.Valid {
		version := int(counts.ActiveRulesetVersion.Int64)
		summary.ActiveRulesetVersion = &version
	}
	return summary, nil
}

func (r *Repository) ListRoles(ctx context.Context) ([]models.Role, error) {
	var roles []models.Role
	err := r.db.WithContext(ctx).Order("id").Find(&roles).Error
	return roles, err
}

func (r *Repository) CreateCustomer(ctx context.Context, customer *models.Customer) error {
	return r.db.WithContext(ctx).Create(customer).Error
}

func (r *Repository) ListCustomers(ctx context.Context) ([]models.Customer, error) {
	var customers []models.Customer
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&customers).Error
	return customers, err
}

func (r *Repository) GetCustomer(ctx context.Context, id string) (*models.Customer, error) {
	var customer models.Customer
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&customer).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *Repository) UpdateCustomer(ctx context.Context, id string, customer *models.Customer) error {
	result := r.db.WithContext(ctx).Model(&models.Customer{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       customer.Status,
		"home_country": customer.HomeCountry,
		"home_city":    customer.HomeCity,
		"updated_at":   gorm.Expr("now()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) DeleteCustomer(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Customer{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) CreateCard(ctx context.Context, card *models.Card) error {
	return r.db.WithContext(ctx).Create(card).Error
}

func (r *Repository) ListCards(ctx context.Context) ([]models.Card, error) {
	var cards []models.Card
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&cards).Error
	return cards, err
}

func (r *Repository) GetCard(ctx context.Context, id string) (*models.Card, error) {
	var card models.Card
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&card).Error; err != nil {
		return nil, err
	}
	return &card, nil
}

func (r *Repository) UpdateCard(ctx context.Context, id string, card *models.Card) error {
	result := r.db.WithContext(ctx).Model(&models.Card{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     card.Status,
		"updated_at": gorm.Expr("now()"),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) DeleteCard(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Card{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) CreateAuthorizationAttempt(ctx context.Context, attempt *models.AuthorizationAttempt) error {
	return r.db.WithContext(ctx).Create(attempt).Error
}

func (r *Repository) ListAuthorizationAttempts(ctx context.Context) ([]models.AuthorizationAttempt, error) {
	var attempts []models.AuthorizationAttempt
	err := r.db.WithContext(ctx).Order("occurred_at DESC").Find(&attempts).Error
	return attempts, err
}

var _ UserRepository = (*Repository)(nil)
var _ AuditLogRepository = (*Repository)(nil)
var _ RulesetRepository = (*Repository)(nil)
var _ RoleRepository = (*Repository)(nil)
var _ DashboardRepository = (*Repository)(nil)
var _ CustomerRepository = (*Repository)(nil)
var _ CardRepository = (*Repository)(nil)
var _ AuthorizationAttemptRepository = (*Repository)(nil)
