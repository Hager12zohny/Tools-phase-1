import { useState } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { HOME_BY_ROLE, useAuth } from '../AuthContext.jsx'
import useForm from '../useForm.js'
import { validateLogin } from '../validation.js'
import Field from '../components/Field.jsx'
import Alert from '../components/Alert.jsx'

export default function Login() {
  const { user, signIn } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const { values: form, errors, setErrors, onChange, onBlur, validateAll } =
    useForm({ email: '', password: '' }, validateLogin)
  const [message, setMessage] = useState('')
  const [submitting, setSubmitting] = useState(false)

  if (user) return <Navigate to={HOME_BY_ROLE[user.role]} replace />

  async function handleSubmit(e) {
    e.preventDefault()
    setMessage('')
    if (!validateAll()) return
    setSubmitting(true)
    try {
      const res = await api('/auth/login', { method: 'POST', body: form })
      signIn(res)
      navigate(location.state?.from || HOME_BY_ROLE[res.user.role], { replace: true })
    } catch (err) {
      setErrors(err.fields || {})
      setMessage(err.message === 'validation failed' ? 'Please fix the highlighted fields.' : err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section className="card narrow">
      <h1>Log in</h1>
      <Alert>{message}</Alert>
      <form onSubmit={handleSubmit} noValidate>
        <Field label="Email" name="email" type="email" autoComplete="email" required
          value={form.email} onChange={onChange} onBlur={onBlur} error={errors.email} />
        <Field label="Password" name="password" type="password" autoComplete="current-password" required
          value={form.password} onChange={onChange} onBlur={onBlur} error={errors.password} />
        <button className="btn" type="submit" disabled={submitting}>
          {submitting ? 'Logging in…' : 'Log in'}
        </button>
      </form>
      <p className="muted">
        No account? <Link to="/register">Register</Link>
      </p>
    </section>
  )
}
