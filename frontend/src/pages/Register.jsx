import { useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { HOME_BY_ROLE, useAuth } from '../AuthContext.jsx'
import useForm from '../useForm.js'
import { validateRegister } from '../validation.js'
import Field from '../components/Field.jsx'
import Alert from '../components/Alert.jsx'

const EMPTY = { name: '', email: '', phone: '', password: '', role: 'user' }

export default function Register() {
  const { user, signIn } = useAuth()
  const navigate = useNavigate()
  const { values: form, errors, setErrors, onChange, onBlur, validateAll } = useForm(EMPTY, validateRegister)
  const [message, setMessage] = useState('')
  const [submitting, setSubmitting] = useState(false)

  if (user) return <Navigate to={HOME_BY_ROLE[user.role]} replace />

  async function handleSubmit(e) {
    e.preventDefault()
    setMessage('')
    if (!validateAll()) {
      setMessage('Please fix the highlighted fields.')
      return
    }
    setSubmitting(true)
    try {
      const res = await api('/auth/register', { method: 'POST', body: form })
      signIn(res)
      navigate(HOME_BY_ROLE[res.user.role], { replace: true })
    } catch (err) {
      setErrors(err.fields || {})
      setMessage(err.message === 'validation failed' ? 'Please fix the highlighted fields.' : err.message)
    } finally {
      setSubmitting(false)
    }
  }

  const field = { onChange, onBlur }

  return (
    <section className="card narrow">
      <h1>Create an account</h1>
      <Alert>{message}</Alert>
      <form onSubmit={handleSubmit} noValidate>
        <Field label="Full name" name="name" autoComplete="name" required maxLength={60}
          value={form.name} error={errors.name} {...field} />
        <Field label="Email" name="email" type="email" autoComplete="email" required maxLength={254}
          value={form.email} error={errors.email} {...field} />
        <Field label="Mobile number" name="phone" type="tel" inputMode="tel" autoComplete="tel"
          placeholder="01012345678" required maxLength={16}
          value={form.phone} error={errors.phone} {...field} />
        <Field label="Password (8+ characters, a letter and a number)" name="password" type="password"
          autoComplete="new-password" required minLength={8} maxLength={72}
          value={form.password} error={errors.password} {...field} />
        <Field label="I am a" name="role" as="select" value={form.role} error={errors.role} {...field}>
          <option value="user">Business owner (send packages)</option>
          <option value="courier">Courier (deliver packages)</option>
        </Field>
        <button className="btn" type="submit" disabled={submitting}>
          {submitting ? 'Creating account…' : 'Register'}
        </button>
      </form>
      <p className="muted">
        Already registered? <Link to="/login">Log in</Link>
      </p>
    </section>
  )
}
