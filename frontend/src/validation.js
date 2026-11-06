const EMAIL = /^[a-z0-9](?:[a-z0-9._%+-]{0,62}[a-z0-9])?@(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$/
const EGYPT_MOBILE = /^01[0125][0-9]{8}$/
const NAME_CHARS = /^[\p{L}\p{M}' .-]+$/u
const STARTS_WITH_LETTER = /^\p{L}/u

export const MAX_WEIGHT_KG = 100
export const MAX_FEE = 10000
export const MAX_DAYS_AHEAD = 30
const SLOT_END_HOUR = { morning: 12, afternoon: 17, evening: 21 }

const collapse = (s) => s.trim().replace(/\s+/g, ' ')
const length = (s) => [...s].length

export function normalizePhone(p) {
  p = p.trim().replace(/[\s\-().]/g, '')
  if (p.startsWith('+20')) return '0' + p.slice(3)
  if (p.startsWith('0020')) return '0' + p.slice(4)
  if (p.startsWith('20') && p.length === 12) return '0' + p.slice(2)
  return p
}

export function emailError(value) {
  const e = value.trim().toLowerCase()
  if (!e) return 'Email is required'
  if (e.length > 254) return 'Email must be at most 254 characters'
  if (!EMAIL.test(e) || e.includes('..')) return 'Enter a valid email address, e.g. name@example.com'
  return ''
}

export function phoneError(label, value) {
  const p = normalizePhone(value)
  if (!p) return `${label} is required`
  if (!EGYPT_MOBILE.test(p)) return 'Enter a valid Egyptian mobile number (11 digits starting with 010, 011, 012 or 015)'
  return ''
}

export function nameError(label, value) {
  const n = collapse(value)
  if (!n) return `${label} is required`
  if (length(n) < 3) return `${label} must be at least 3 characters`
  if (length(n) > 60) return `${label} must be at most 60 characters`
  if (!NAME_CHARS.test(n) || !STARTS_WITH_LETTER.test(n)) {
    return `${label} can only contain letters, spaces, apostrophes, dots and hyphens`
  }
  return ''
}

export function passwordError(p) {
  if (!p) return 'Password is required'
  if (p.length < 8) return 'Password must be at least 8 characters'
  if (p.length > 72) return 'Password must be at most 72 characters'
  if (p.trim() !== p) return 'Password cannot start or end with a space'
  if (!/\p{L}/u.test(p) || !/\d/.test(p)) return 'Password must contain at least one letter and one number'
  return ''
}

function textError(label, value, min, max) {
  const s = collapse(value)
  if (!s) return `${label} is required`
  if (length(s) < min) return `${label} is too short (at least ${min} characters)`
  if (length(s) > max) return `${label} is too long (at most ${max} characters)`
  return ''
}

const maxTwoDecimals = (s) => /^\d+(\.\d{1,2})?$/.test(s.trim())

function weightError(value) {
  if (String(value).trim() === '') return 'Weight is required'
  const w = Number(value)
  if (Number.isNaN(w)) return 'Weight must be a number'
  if (w <= 0) return 'Weight must be greater than 0'
  if (w > MAX_WEIGHT_KG) return `Weight cannot exceed ${MAX_WEIGHT_KG} kg`
  if (!maxTwoDecimals(String(value))) return 'Weight can have at most 2 decimal places'
  return ''
}

function feeError(value) {
  if (String(value).trim() === '') return 'Delivery fee is required'
  const f = Number(value)
  if (Number.isNaN(f)) return 'Delivery fee must be a number'
  if (f < 0) return 'Delivery fee cannot be negative'
  if (f > MAX_FEE) return 'Delivery fee cannot exceed 10,000 EGP'
  if (!maxTwoDecimals(String(value))) return 'Delivery fee can have at most 2 decimal places'
  return ''
}

export function cairoNow() {
  const now = new Date()
  const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Africa/Cairo' }).format(now)
  const hour = Number(new Intl.DateTimeFormat('en-GB', { timeZone: 'Africa/Cairo', hour: '2-digit', hourCycle: 'h23' }).format(now))
  return { date, hour }
}

export function addDays(isoDate, days) {
  const d = new Date(`${isoDate}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

const compact = (errs) => Object.fromEntries(Object.entries(errs).filter(([, v]) => v))

export function validateRegister(f) {
  return compact({
    name: nameError('Name', f.name),
    email: emailError(f.email),
    phone: phoneError('Phone', f.phone),
    password: passwordError(f.password),
    role: ['user', 'courier'].includes(f.role) ? '' : 'Choose either business owner or courier',
  })
}

export function validateLogin(f) {
  return compact({
    email: emailError(f.email),
    password: f.password ? '' : 'Password is required',
  })
}

export function validateOrder(f) {
  const { date: today, hour } = cairoNow()
  const errs = {
    pickup_address: textError('Pickup location', f.pickup_address, 10, 300),
    dropoff_address: textError('Drop-off location', f.dropoff_address, 10, 300),
    recipient_name: nameError('Recipient name', f.recipient_name),
    recipient_phone: phoneError('Recipient phone', f.recipient_phone),
    package_description: textError('Package details', f.package_description, 3, 500),
    package_weight_kg: weightError(f.package_weight_kg),
    delivery_fee: feeError(f.delivery_fee),
    delivery_time_slot: SLOT_END_HOUR[f.delivery_time_slot] ? '' : 'Choose morning, afternoon or evening',
  }
  if (!errs.dropoff_address && collapse(f.pickup_address).toLowerCase() === collapse(f.dropoff_address).toLowerCase()) {
    errs.dropoff_address = 'Drop-off location must differ from pickup location'
  }
  if (!f.delivery_date) errs.delivery_date = 'Delivery date is required'
  else if (f.delivery_date < today) errs.delivery_date = 'Delivery date cannot be in the past'
  else if (f.delivery_date > addDays(today, MAX_DAYS_AHEAD)) errs.delivery_date = 'Delivery date must be within the next 30 days'
  else if (f.delivery_date === today && SLOT_END_HOUR[f.delivery_time_slot] && hour >= SLOT_END_HOUR[f.delivery_time_slot] - 1) {
    errs.delivery_time_slot = 'This time slot is too soon for today; choose a later slot or another day'
  }
  return compact(errs)
}
