import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Navigate, useNavigate } from 'react-router-dom'
import { z } from 'zod'
import { ErrorList } from '../components/ErrorList'
import { useAuth } from '../context/AuthContext'
import { api, ApiError } from '../lib/api'
import { mapErrors } from '../lib/errors'

const schema = z.object({
  image: z.string().optional(),
  username: z.string().min(1),
  bio: z.string().optional(),
  email: z.string().email(),
  password: z.string().optional(),
})

type SettingsValues = z.infer<typeof schema>

export function SettingsPage() {
  const { t } = useTranslation()
  const { user, token, setAuthenticatedUser, logout } = useAuth()
  const navigate = useNavigate()
  const [errors, setErrors] = useState<string[]>([])
  const form = useForm<SettingsValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      image: '',
      username: '',
      bio: '',
      email: '',
      password: '',
    },
  })

  useEffect(() => {
    if (user) {
      form.reset({
        image: user.image ?? '',
        username: user.username,
        bio: user.bio,
        email: user.email,
        password: '',
      })
    }
  }, [form, user])

  const mutation = useMutation({
    mutationFn: async (values: SettingsValues) => {
      if (!token) {
        throw new Error('Missing token')
      }
      return api.updateUser(token, {
        image: values.image,
        username: values.username,
        bio: values.bio,
        email: values.email,
        password: values.password || undefined,
      })
    },
    onSuccess: ({ user }) => {
      setAuthenticatedUser(user)
      void navigate(`/profile/${user.username}`)
    },
    onError: (error) => {
      if (error instanceof ApiError) {
        setErrors(mapErrors(error.payload, t))
      }
    },
  })

  if (!user || !token) {
    return <Navigate to="/login" replace />
  }

  return (
    <div className="settings-page">
      <div className="container page">
        <div className="row">
          <div className="col-md-6 offset-md-3 col-xs-12">
            <h1 className="text-xs-center">{t('settings')}</h1>
            <ErrorList errors={errors} />
            <form
              onSubmit={form.handleSubmit((values) => {
                setErrors([])
                mutation.mutate(values)
              })}
            >
              <fieldset>
                <fieldset className="form-group">
                  <input className="form-control" placeholder={t('image')} {...form.register('image')} />
                </fieldset>
                <fieldset className="form-group">
                  <input className="form-control form-control-lg" placeholder={t('username')} {...form.register('username')} />
                </fieldset>
                <fieldset className="form-group">
                  <textarea className="form-control form-control-lg" rows={8} placeholder={t('bio')} {...form.register('bio')} />
                </fieldset>
                <fieldset className="form-group">
                  <input className="form-control form-control-lg" placeholder={t('email')} {...form.register('email')} />
                </fieldset>
                <fieldset className="form-group">
                  <input
                    className="form-control form-control-lg"
                    type="password"
                    placeholder={t('password')}
                    {...form.register('password')}
                  />
                </fieldset>
                <button className="btn btn-lg btn-primary pull-xs-right" type="submit">
                  {t('updateSettings')}
                </button>
              </fieldset>
            </form>
            <hr />
            <button
              className="btn btn-outline-danger"
              type="button"
              onClick={() => {
                logout()
                void navigate('/')
              }}
            >
              {t('logout')}
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
