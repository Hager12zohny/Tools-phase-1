package courier

import "bostalite/internal/orders"

var previousStatus = map[string]string{
	orders.StatusPickedUp:  orders.StatusAccepted,
	orders.StatusInTransit: orders.StatusPickedUp,
	orders.StatusDelivered: orders.StatusInTransit,
}

var statusNotes = map[string]string{
	orders.StatusPickedUp:  "Package picked up",
	orders.StatusInTransit: "Package in transit",
	orders.StatusDelivered: "Package delivered",
}
