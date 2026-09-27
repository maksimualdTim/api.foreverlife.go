package telegram

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/service"
)

type AuthService interface {
	StartTelegramActivation(
		ctx context.Context,
		input service.StartTelegramActivationInput,
	) error

	VerifyTelegramContact(
		ctx context.Context,
		input service.VerifyTelegramContactInput,
	) error
}

type Listener struct {
	client *Client
	auth   AuthService
}

func NewListener(
	client *Client,
	authService AuthService,
) *Listener {
	return &Listener{
		client: client,
		auth:   authService,
	}
}

func (l *Listener) Run(
	ctx context.Context,
) error {
	var offset int64

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		updates, err := l.getUpdates(
			ctx,
			offset,
		)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf(
				"telegram getUpdates: %v",
				err,
			)

			select {
			case <-ctx.Done():
				return ctx.Err()

			case <-time.After(time.Second):
				continue
			}
		}

		for _, update := range updates {
			offset = update.UpdateID + 1

			if err := l.handleUpdate(
				ctx,
				update,
			); err != nil {
				log.Printf(
					"telegram update %d: %v",
					update.UpdateID,
					err,
				)
			}
		}
	}
}
func (l *Listener) getUpdates(
	ctx context.Context,
	offset int64,
) ([]Update, error) {
	var updates []Update

	err := l.client.call(
		ctx,
		"getUpdates",
		map[string]any{
			"offset":  offset,
			"timeout": 30,
			"allowed_updates": []string{
				"message",
			},
		},
		&updates,
	)

	return updates, err
}

func (l *Listener) handleUpdate(
	ctx context.Context,
	update Update,
) error {
	if update.Message == nil {
		return nil
	}

	message := update.Message

	if strings.HasPrefix(
		message.Text,
		"/start ",
	) {
		token := strings.TrimSpace(
			strings.TrimPrefix(
				message.Text,
				"/start ",
			),
		)

		return l.handleStart(
			ctx,
			message,
			token,
		)
	}

	if message.Contact != nil {
		return l.handleContact(
			ctx,
			message,
		)
	}

	return nil
}

func (l *Listener) handleStart(
	ctx context.Context,
	message *Message,
	token string,
) error {
	err := l.auth.StartTelegramActivation(
		ctx,
		service.StartTelegramActivationInput{
			Token:          token,
			TelegramUserID: message.From.ID,
		},
	)
	if err != nil {
		return l.sendText(
			ctx,
			message.Chat.ID,
			"Activation link is invalid or expired.",
		)
	}

	return l.requestContact(
		ctx,
		message.Chat.ID,
	)
}

func (l *Listener) handleContact(
	ctx context.Context,
	message *Message,
) error {
	contact := message.Contact

	if contact.UserID == 0 ||
		contact.UserID != message.From.ID {
		return l.sendText(
			ctx,
			message.Chat.ID,
			"Please send your own phone number using the button below.",
		)
	}

	var username *string

	if message.From.Username != "" {
		username = &message.From.Username
	}

	err := l.auth.VerifyTelegramContact(
		ctx,
		service.VerifyTelegramContactInput{
			TelegramUserID: message.From.ID,
			Phone:          contact.PhoneNumber,
			Username:       username,
		},
	)

	switch {
	case errors.Is(
		err,
		service.ErrTelegramPhoneMismatch,
	):
		return l.sendText(
			ctx,
			message.Chat.ID,
			"Номер не совпадает с указанным при регистрации.",
		)

	case err != nil:
		log.Println(err)
		return l.sendText(
			ctx,
			message.Chat.ID,
			"Активация аккаунта не может быть завершена по неизвестной причине.",
		)
	}

	return l.sendActivationSuccess(
		ctx,
		message.Chat.ID,
	)
}

func (l *Listener) requestContact(
	ctx context.Context,
	chatID int64,
) error {
	return l.client.call(
		ctx,
		"sendMessage",
		map[string]any{
			"chat_id": chatID,
			"text":    "Чтобы подтвердить ваш номер, нажмите «Поделиться контактом». Мы сравним его с номером, указанным при регистрации.",
			"reply_markup": map[string]any{
				"keyboard": [][]any{
					{
						map[string]any{
							"text":            "Поделиться контактом",
							"request_contact": true,
						},
					},
				},
				"resize_keyboard":   true,
				"one_time_keyboard": true,
			},
		},
		nil,
	)
}

func (l *Listener) sendActivationSuccess(
	ctx context.Context,
	chatID int64,
) error {
	return l.client.call(
		ctx,
		"sendMessage",
		map[string]any{
			"chat_id": chatID,
			"text":    "Номер  успешно подтверждён.✅",
			"reply_markup": map[string]any{
				"remove_keyboard": true,
			},
		},
		nil,
	)
}

func (l *Listener) sendText(
	ctx context.Context,
	chatID int64,
	text string,
) error {
	return l.client.call(
		ctx,
		"sendMessage",
		map[string]any{
			"chat_id": chatID,
			"text":    text,
		},
		nil,
	)
}
