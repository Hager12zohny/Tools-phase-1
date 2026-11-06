export default function Field({ label, name, error, as = 'input', children, ...props }) {
  const Control = as
  const errorId = error ? `${name}-error` : undefined
  return (
    <div className="field">
      <label htmlFor={name}>{label}</label>
      <Control
        id={name}
        name={name}
        aria-invalid={error ? 'true' : undefined}
        aria-describedby={errorId}
        {...props}
      >
        {children}
      </Control>
      {error && (
        <p className="field-error" id={errorId}>
          {error}
        </p>
      )}
    </div>
  )
}
