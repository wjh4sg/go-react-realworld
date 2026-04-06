import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Navigate, useNavigate, useParams } from 'react-router-dom'
import { z } from 'zod'
import { ErrorList } from '../components/ErrorList'
import { useAuth } from '../context/AuthContext'
import { api, ApiError } from '../lib/api'
import { mapErrors } from '../lib/errors'

const schema = z.object({
  title: z.string().min(1),
  description: z.string().min(1),
  body: z.string().min(1),
  tags: z.string().optional(),
})

type EditorValues = z.infer<typeof schema>

export function EditorPage() {
  const { slug } = useParams()
  const { t } = useTranslation()
  const { user, token } = useAuth()
  const navigate = useNavigate()
  const [errors, setErrors] = useState<string[]>([])

  const form = useForm<EditorValues>({
    resolver: zodResolver(schema),
    defaultValues: { title: '', description: '', body: '', tags: '' },
  })

  const articleQuery = useQuery({
    queryKey: ['article-editor', slug],
    queryFn: () => api.getArticle(slug!),
    enabled: Boolean(slug),
  })

  useEffect(() => {
    if (articleQuery.data?.article) {
      form.reset({
        title: articleQuery.data.article.title,
        description: articleQuery.data.article.description,
        body: articleQuery.data.article.body,
        tags: articleQuery.data.article.tagList.join(', '),
      })
    }
  }, [articleQuery.data, form])

  const mutation = useMutation({
    mutationFn: async (values: EditorValues) => {
      if (!token) {
        throw new Error('Missing token')
      }

      const payload = {
        title: values.title,
        description: values.description,
        body: values.body,
        tagList: values.tags
          ?.split(',')
          .map((tag) => tag.trim())
          .filter(Boolean) ?? [],
      }

      if (slug) {
        return api.updateArticle(token, slug, payload)
      }
      return api.createArticle(token, payload)
    },
    onSuccess: ({ article }) => {
      void navigate(`/article/${article.slug}`)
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
    <div className="editor-page">
      <div className="container page">
        <div className="row">
          <div className="col-md-10 offset-md-1 col-xs-12">
            <ErrorList errors={errors} />
            <form
              onSubmit={form.handleSubmit((values) => {
                setErrors([])
                mutation.mutate(values)
              })}
            >
              <fieldset>
                <fieldset className="form-group">
                  <input className="form-control form-control-lg" placeholder={t('title')} {...form.register('title')} />
                </fieldset>
                <fieldset className="form-group">
                  <input className="form-control" placeholder={t('description')} {...form.register('description')} />
                </fieldset>
                <fieldset className="form-group">
                  <textarea className="form-control" rows={8} placeholder={t('editorPlaceholder')} {...form.register('body')} />
                </fieldset>
                <fieldset className="form-group">
                  <input className="form-control" placeholder={t('tags')} {...form.register('tags')} />
                </fieldset>
                <button className="btn btn-lg pull-xs-right btn-primary" type="submit">
                  {t('publishArticle')}
                </button>
              </fieldset>
            </form>
          </div>
        </div>
      </div>
    </div>
  )
}
