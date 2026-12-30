package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/utils"

	"github.com/gocraft/dbr/v2"
)

const tgBotTable = "tg_bot"

// TgBotRepository TG Bot 配置数据访问。Bot Token 入库前加密，读出后解密。
type TgBotRepository struct {
	secret string
}

func NewTgBotRepository(secret string) *TgBotRepository {
	return &TgBotRepository{secret: secret}
}

func (r *TgBotRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *TgBotRepository) Create(ctx context.Context, bot *model.TgBot) error {
	if bot == nil {
		return fmt.Errorf("tg bot is nil")
	}
	secretToken := strings.TrimSpace(bot.SecretToken)
	botToken := strings.TrimSpace(bot.BotToken)
	if secretToken == "" {
		return fmt.Errorf("secret token is required")
	}
	if botToken == "" {
		return fmt.Errorf("bot token is required")
	}

	encrypted, err := utils.Encrypt(botToken, r.secret)
	if err != nil {
		return fmt.Errorf("encrypt bot token: %w", err)
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	status := bot.Status
	if status != model.TgBotStatusDisabled && status != model.TgBotStatusEnabled {
		status = model.TgBotStatusEnabled
	}

	webhookStatus := bot.WebhookStatus
	if webhookStatus != model.TgBotWebhookStatusPending &&
		webhookStatus != model.TgBotWebhookStatusSuccess &&
		webhookStatus != model.TgBotWebhookStatusFailed &&
		webhookStatus != model.TgBotWebhookStatusCancelled {
		webhookStatus = model.TgBotWebhookStatusPending
	}

	result, err := sess.InsertInto(tgBotTable).
		Columns("secret_token", "name", "bot_token", "relay_url", "remark", "status", "webhook_status").
		Values(secretToken, strings.TrimSpace(bot.Name), encrypted, strings.TrimSpace(bot.RelayURL), strings.TrimSpace(bot.Remark), status, webhookStatus).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	bot.ID = uint64(id)
	bot.SecretToken = secretToken
	bot.Name = strings.TrimSpace(bot.Name)
	bot.BotToken = botToken
	bot.RelayURL = strings.TrimSpace(bot.RelayURL)
	bot.Remark = strings.TrimSpace(bot.Remark)
	bot.Status = status
	bot.WebhookStatus = webhookStatus
	return nil
}

func (r *TgBotRepository) GetByID(ctx context.Context, id uint64) (*model.TgBot, error) {
	return r.getOne(ctx, true, "id = ?", id)
}

func (r *TgBotRepository) GetBySecretToken(ctx context.Context, secretToken string) (*model.TgBot, error) {
	secretToken = strings.TrimSpace(secretToken)
	if secretToken == "" {
		return nil, nil
	}
	return r.getOne(ctx, true, "secret_token = ?", secretToken)
}

// TgBotListFilter TG Bot 列表筛选。空值表示不筛选。
type TgBotListFilter struct {
	ID          uint64
	Name        string
	SecretToken string
	Status      *int8
}

func (r *TgBotRepository) List(ctx context.Context, filter TgBotListFilter, offset, limit int) ([]model.TgBot, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	bots := make([]model.TgBot, 0)
	stmt := applyTgBotFilter(sess.Select("*").From(tgBotTable), filter)
	_, err = stmt.OrderBy("id ASC").Offset(uint64(offset)).Limit(uint64(limit)).LoadContext(ctx, &bots)
	if err != nil {
		return nil, err
	}
	return bots, nil
}

func (r *TgBotRepository) Count(ctx context.Context, filter TgBotListFilter) (int64, error) {
	sess, err := r.session()
	if err != nil {
		return 0, err
	}

	var total int64
	stmt := applyTgBotFilter(sess.Select("COUNT(*)").From(tgBotTable), filter)
	if err := stmt.LoadOneContext(ctx, &total); err != nil {
		return 0, err
	}
	return total, nil
}

func applyTgBotFilter(stmt *dbr.SelectStmt, filter TgBotListFilter) *dbr.SelectStmt {
	if filter.ID > 0 {
		stmt = stmt.Where("id = ?", filter.ID)
	}
	if name := strings.TrimSpace(filter.Name); name != "" {
		stmt = stmt.Where("name LIKE ?", "%"+escapeLike(name)+"%")
	}
	if secretToken := strings.TrimSpace(filter.SecretToken); secretToken != "" {
		stmt = stmt.Where("secret_token = ?", secretToken)
	}
	if filter.Status != nil {
		stmt = stmt.Where("status = ?", *filter.Status)
	}
	return stmt
}

// Update 更新 Bot 配置。botToken 为空表示不改 Token；非空时传入明文，入库前加密。
func (r *TgBotRepository) Update(ctx context.Context, id uint64, secretToken, name, botToken, relayURL, remark string, updateToken bool) error {
	sess, err := r.session()
	if err != nil {
		return err
	}

	stmt := sess.Update(tgBotTable).
		Set("secret_token", secretToken).
		Set("name", name).
		Set("relay_url", relayURL).
		Set("remark", remark).
		Where("id = ?", id)
	if updateToken {
		encrypted, err := utils.Encrypt(botToken, r.secret)
		if err != nil {
			return fmt.Errorf("encrypt bot token: %w", err)
		}
		stmt = stmt.Set("bot_token", encrypted)
	}
	_, err = stmt.ExecContext(ctx)
	return err
}

func (r *TgBotRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(tgBotTable).Set("status", status).Where("id = ?", id).ExecContext(ctx)
	return err
}

func (r *TgBotRepository) UpdateWebhookStatus(ctx context.Context, id uint64, webhookStatus int8) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(tgBotTable).Set("webhook_status", webhookStatus).Where("id = ?", id).ExecContext(ctx)
	return err
}

func (r *TgBotRepository) getOne(ctx context.Context, decrypt bool, where string, arg any) (*model.TgBot, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var bot model.TgBot
	err = sess.Select("*").From(tgBotTable).Where(where, arg).LoadOneContext(ctx, &bot)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if decrypt {
		if err := r.decryptBot(&bot); err != nil {
			return nil, err
		}
	}
	return &bot, nil
}

func (r *TgBotRepository) decryptBot(bot *model.TgBot) error {
	plain, err := utils.Decrypt(bot.BotToken, r.secret)
	if err != nil {
		return fmt.Errorf("decrypt bot token: %w", err)
	}
	bot.BotToken = plain
	return nil
}
