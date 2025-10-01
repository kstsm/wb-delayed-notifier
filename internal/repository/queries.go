package repository

const (
	CreateNotification = `
	INSERT INTO notifications (id, 
	                           telegram_id, 
	                           channel, 
	                           payload, 
	                           send_at, 
	                           status, 
	                           attempts, 
	                           created_at,
	                           updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
`
	GetNotificationStatus = `
	SELECT status 
	FROM notifications 
	WHERE id=$1
`
	UpdateNotificationStatus = `
	UPDATE notifications
	SET status = $2, updated_at = now()
	WHERE id = $1
	RETURNING id
`
	GetAllNotifications = `
	SELECT 
	    id, telegram_id, 
	    channel, 
	    payload, 
	    send_at, 
	    status, 
	    attempts, 
	    created_at, 
	    updated_at, 
	    last_error
	FROM notifications 
	ORDER BY created_at DESC
`

	UpdateNotificationAttempts = `
	UPDATE notifications
	SET attempts = $2, last_error = $3, updated_at = now()
	WHERE id = $1
	RETURNING id
`
)
