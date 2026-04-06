import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { z } from 'zod'
import { ErrorList } from '../components/ErrorList'
import { useAuth } from '../context/AuthContext'
import { api, ApiError } from '../lib/api'
import { mapErrors } from '../lib/errors'

const baseSchema = z.object({
  username: z.string().optional(),
  email: z.string().email(),
  password: z.string().min(1),
})

type AuthValues = z.infer<typeof baseSchema>

export function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const { t } = useTranslation()
  const { user, setAuthenticatedUser } = useAuth()
  const navigate = useNavigate()
  const [errors, setErrors] = useState<string[]>([])

  const schema = baseSchema.superRefine((values, ctx) => {
    if (mode === 'register' && !values.username?.trim()) {
      ctx.addIssue({
        code: 'custom',
        path: ['username'],
        message: 'username is required',
      })
    }
  })

  const form = useForm<AuthValues>({
    resolver: zodResolver(schema),
    defaultValues: { username: '', email: '', password: '' },
  })

  const mutation = useMutation({
    mutationFn: async (values: AuthValues) => {
      if (mode === 'login') {
        return api.login(values.email, values.password)
      }
      return api.register(values.username ?? '', values.email, values.password)
    },
    onSuccess: ({ user }) => {
      setAuthenticatedUser(user)
      void navigate('/')
    },
    onError: (error) => {
      if (error instanceof ApiError) {
        setErrors(mapErrors(error.payload, t))
      }
    },
  })

  if (user) {
    return <Navigate to="/" replace />
  }

  return (
    <div className="auth-page">
      <div className="container page">
        <div className="row">
          <div className="col-md-6 offset-md-3 col-xs-12">
            <h1 className="text-xs-center">{mode === 'login' ? t('signIn') : t('signUp')}</h1>
            <p className="text-xs-center">
              {mode === 'login' ? <Link to="/register">{t('needAccount')}</Link> : <Link to="/login">{t('haveAccount')}</Link>}
            </p>
            <ErrorList errors={errors} />
            <form
              onSubmit={form.handleSubmit((values) => {
                setErrors([])
                mutation.mutate(values)
              })}
            >
              {mode === 'register' ? (
                <fieldset className="form-group">
                  <input
                    className="form-control form-control-lg"
                    placeholder={t('username')}
                    aria-label={t('username')}
                    {...form.register('username')}
                  />
                </fieldset>
              ) : null}
              <fieldset className="form-group">
                <input
                  className="form-control form-control-lg"
                  placeholder={t('email')}
                  aria-label={t('email')}
                  {...form.register('email')}
                />
              </fieldset>
              <fieldset className="form-group">
                <input
                  className="form-control form-control-lg"
                  type="password"
                  placeholder={t('password')}
                  aria-label={t('password')}
                  {...form.register('password')}
                />
              </fieldset>
              <button className="btn btn-lg btn-primary pull-xs-right" type="submit">
                {mode === 'login' ? t('signIn') : t('signUp')}
              </button>
            </form>
          </div>
        </div>
      </div>
    </div>
  )
}
