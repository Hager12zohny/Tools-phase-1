export const STATUS_LABELS = {
  pending: 'Pending',
  assigned: 'Assigned',
  accepted: 'Accepted',
  picked_up: 'Picked up',
  in_transit: 'In transit',
  delivered: 'Delivered',
  cancelled: 'Cancelled',
}

export const STATUSES = Object.keys(STATUS_LABELS)

export const TIME_SLOTS = {
  morning: 'Morning (9am – 12pm)',
  afternoon: 'Afternoon (12pm – 5pm)',
  evening: 'Evening (5pm – 9pm)',
}

export function formatMoney(value) {
  return `${Number(value).toFixed(2)} EGP`
}

export function formatDateTime(iso) {
  return new Date(iso).toLocaleString()
}
