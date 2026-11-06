import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { TIME_SLOTS } from '../format.js'
import useForm from '../useForm.js'
import { addDays, cairoNow, MAX_DAYS_AHEAD, MAX_FEE, MAX_WEIGHT_KG, validateOrder } from '../validation.js'
import Field from '../components/Field.jsx'
import Alert from '../components/Alert.jsx'

export default function CreateOrder() {
  const navigate = useNavigate()
  const today = cairoNow().date
  const { values: form, errors, setErrors, onChange, onBlur, validateAll } = useForm(
    {
      pickup_address: '',
      dropoff_address: '',
      recipient_name: '',
      recipient_phone: '',
      package_description: '',
      package_weight_kg: '',
      delivery_fee: '',
      delivery_date: addDays(today, 1),
      delivery_time_slot: 'morning',
    },
    validateOrder,
  )
  const [message, setMessage] = useState('')
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    setMessage('')
    if (!validateAll()) {
      setMessage('Please fix the highlighted fields.')
      return
    }
    setSubmitting(true)
    try {
      const order = await api('/orders', {
        method: 'POST',
        body: {
          ...form,
          package_weight_kg: Number(form.package_weight_kg),
          delivery_fee: Number(form.delivery_fee),
        },
      })
      navigate(`/orders/${order.id}`)
    } catch (err) {
      setErrors(err.fields || {})
      setMessage(err.message === 'validation failed' ? 'Please fix the highlighted fields.' : err.message)
    } finally {
      setSubmitting(false)
    }
  }

  const field = (name, label, props = {}) => (
    <Field label={label} name={name} value={form[name]} onChange={onChange} onBlur={onBlur}
      error={errors[name]} {...props} />
  )

  return (
    <section className="card">
      <h1>Create order</h1>
      <Alert>{message}</Alert>
      <form onSubmit={handleSubmit} noValidate>
        <fieldset>
          <legend>Locations</legend>
          {field('pickup_address', 'Pickup location', { as: 'textarea', rows: 2, required: true, maxLength: 300 })}
          {field('dropoff_address', 'Drop-off location', { as: 'textarea', rows: 2, required: true, maxLength: 300 })}
        </fieldset>
        <fieldset>
          <legend>Recipient</legend>
          <div className="grid-2">
            {field('recipient_name', 'Recipient name', { required: true, maxLength: 60 })}
            {field('recipient_phone', 'Recipient mobile', {
              type: 'tel', inputMode: 'tel', placeholder: '01012345678', required: true, maxLength: 16,
            })}
          </div>
        </fieldset>
        <fieldset>
          <legend>Package</legend>
          {field('package_description', 'Package details', { as: 'textarea', rows: 3, required: true, maxLength: 500 })}
          <div className="grid-2">
            {field('package_weight_kg', `Weight (kg, max ${MAX_WEIGHT_KG})`, {
              type: 'number', inputMode: 'decimal', min: 0.01, max: MAX_WEIGHT_KG, step: 0.01, required: true,
            })}
            {field('delivery_fee', 'Delivery fee (EGP)', {
              type: 'number', inputMode: 'decimal', min: 0, max: MAX_FEE, step: 0.01, required: true,
            })}
          </div>
        </fieldset>
        <fieldset>
          <legend>Delivery time</legend>
          <div className="grid-2">
            {field('delivery_date', 'Delivery date', {
              type: 'date', min: today, max: addDays(today, MAX_DAYS_AHEAD), required: true,
            })}
            {field('delivery_time_slot', 'Time slot', {
              as: 'select',
              children: Object.entries(TIME_SLOTS).map(([v, l]) => (
                <option key={v} value={v}>{l}</option>
              )),
            })}
          </div>
        </fieldset>
        <button className="btn" type="submit" disabled={submitting}>
          {submitting ? 'Creating…' : 'Create order'}
        </button>
      </form>
    </section>
  )
}
