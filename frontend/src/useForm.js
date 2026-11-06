import { useState } from 'react'

export default function useForm(initial, validate) {
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState({})

  function onChange(e) {
    const { name, value } = e.target
    setValues((v) => ({ ...v, [name]: value }))
    setErrors((errs) => (errs[name] ? { ...errs, [name]: undefined } : errs))
  }

  function onBlur(e) {
    const { name } = e.target
    const msg = validate(values)[name]
    setErrors((errs) => ({ ...errs, [name]: msg }))
  }

  function validateAll() {
    const errs = validate(values)
    setErrors(errs)
    return Object.keys(errs).length === 0
  }

  return { values, errors, setErrors, onChange, onBlur, validateAll }
}
