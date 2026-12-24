package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/1kulture/1kulture-backend/internal/models"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) repoInterfaces.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *models.Order) error {
	if err := r.db.WithContext(ctx).Create(order).Error; err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var o models.Order
	if err := r.db.WithContext(ctx).First(&o, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) FindByReference(ctx context.Context, reference string) (*models.Order, error) {
	var o models.Order
	if err := r.db.WithContext(ctx).First(&o, "reference = ?", reference).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order by reference: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) FindByIdempotencyKey(ctx context.Context, key string) (*models.Order, error) {
	if key == "" {
		return nil, nil
	}
	var o models.Order
	if err := r.db.WithContext(ctx).First(&o, "idempotency_key = ?", key).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order by idempotency key: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) FindByUserAndIdempotencyKey(ctx context.Context, userID uuid.UUID, key string) (*models.Order, error) {
	if key == "" {
		return nil, nil
	}
	var o models.Order
	if err := r.db.WithContext(ctx).First(&o, "user_id = ? AND idempotency_key = ?", userID, key).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order by idempotency key: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) FindWithItems(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var o models.Order
	if err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Tickets").
		Preload("Tickets.TicketType").
		Preload("Tickets.Event").
		First(&o, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order with items: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) FindWithTickets(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var o models.Order
	if err := r.db.WithContext(ctx).
		Preload("Tickets").
		Preload("Tickets.TicketType").
		Preload("Items").
		First(&o, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find order with tickets: %w", err)
	}
	return &o, nil
}

func (r *orderRepository) Update(ctx context.Context, order *models.Order) error {
	if err := r.db.WithContext(ctx).Save(order).Error; err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	return nil
}

func (r *orderRepository) ListByUser(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	var list []models.Order
	var total int64
	q := r.db.WithContext(ctx).Model(&models.Order{}).Where("user_id = ?", userID)
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Preload("Items").
		Preload("Tickets").
		Preload("Tickets.TicketType").
		Preload("Tickets.Event").
		Order("created_at desc").
		Limit(perPage).Offset(offset).
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list orders: %w", err)
	}
	return list, total, nil
}

func (r *orderRepository) ListByEvent(ctx context.Context, eventID uuid.UUID, page, perPage int) ([]models.Order, int64, error) {
	var list []models.Order
	var total int64
	q := r.db.WithContext(ctx).Model(&models.Order{}).Where("event_id = ?", eventID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Preload("Items").
		Order("created_at desc").
		Limit(perPage).Offset(offset).
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list event orders: %w", err)
	}
	return list, total, nil
}

func (r *orderRepository) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, limit int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 5
	}
	var list []models.Order
	if err := r.db.WithContext(ctx).
		Joins("JOIN events ON events.id = orders.event_id AND events.deleted_at IS NULL").
		Where("events.organizer_id = ?", organizerID).
		Preload("Items").
		Order("orders.created_at desc").
		Limit(limit).
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("failed to list organizer orders: %w", err)
	}
	return list, nil
}

func (r *orderRepository) GetOrganizerStats(ctx context.Context, organizerID uuid.UUID) (*repoInterfaces.OrganizerOrderStats, error) {
	var stats repoInterfaces.OrganizerOrderStats
	row := struct {
		TotalOrders int64
		PaidOrders  int64
		GrossMinor  int64
		FeeMinor    int64
		NetMinor    int64
	}{}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total_orders,
			COALESCE(SUM(CASE WHEN o.status = 'paid' THEN 1 ELSE 0 END), 0) AS paid_orders,
			COALESCE(SUM(CASE WHEN o.status = 'paid' THEN o.total_minor ELSE 0 END), 0) AS gross_minor,
			COALESCE(SUM(CASE WHEN o.status = 'paid' THEN o.commission_minor ELSE 0 END), 0) AS fee_minor,
			COALESCE(SUM(CASE WHEN o.status = 'paid' THEN o.organizer_net_minor ELSE 0 END), 0) AS net_minor
		FROM orders o
		JOIN events e ON e.id = o.event_id AND e.deleted_at IS NULL
		WHERE e.organizer_id = ? AND o.deleted_at IS NULL
	`, organizerID).Scan(&row).Error; err != nil {
		return nil, fmt.Errorf("failed to query organizer order stats: %w", err)
	}
	var ticketsSold int64
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(oi.quantity), 0)
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id AND o.deleted_at IS NULL
		JOIN events e ON e.id = o.event_id AND e.deleted_at IS NULL
		WHERE e.organizer_id = ? AND o.status = 'paid' AND oi.deleted_at IS NULL
	`, organizerID).Scan(&ticketsSold).Error; err != nil {
		return nil, fmt.Errorf("failed to query organizer tickets sold: %w", err)
	}
	stats.TotalOrders = row.TotalOrders
	stats.PaidOrders = row.PaidOrders
	stats.GrossRevenueMinor = row.GrossMinor
	stats.PlatformFeeMinor = row.FeeMinor
	stats.NetRevenueMinor = row.NetMinor
	stats.TicketsSold = ticketsSold
	return &stats, nil
}

func (r *orderRepository) FindExpiredPending(ctx context.Context, before time.Time, limit int) ([]models.Order, error) {
	var list []models.Order
	if err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at < ?", models.OrderStatusPending, before).
		Order("expires_at asc").
		Limit(limit).
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("failed to find expired orders: %w", err)
	}
	return list, nil
}
