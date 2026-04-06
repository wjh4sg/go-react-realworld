import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { marked } from 'marked'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { api, ApiError } from '../lib/api'
import { mapErrors } from '../lib/errors'
import { ErrorList } from '../components/ErrorList'

export function ArticlePage() {
  const { slug = '' } = useParams()
  const { user, token } = useAuth()
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [commentBody, setCommentBody] = useState('')
  const [errors, setErrors] = useState<string[]>([])

  const articleQuery = useQuery({
    queryKey: ['article', slug, user?.username],
    queryFn: () => api.getArticle(slug, token ?? undefined),
  })

  const commentsQuery = useQuery({
    queryKey: ['comments', slug, user?.username],
    queryFn: () => api.listComments(slug, token ?? undefined),
  })

  const article = articleQuery.data?.article
  const articleHtml = article ? (marked.parse(article.body, { async: false }) as string) : ''

  const favoriteMutation = useMutation({
    mutationFn: async () => {
      if (!token || !article) {
        return
      }
      return article.favorited ? api.unfavoriteArticle(token, article.slug) : api.favoriteArticle(token, article.slug)
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['article', slug] })
      await queryClient.invalidateQueries({ queryKey: ['articles'] })
    },
  })

  const followMutation = useMutation({
    mutationFn: async () => {
      if (!token || !article) {
        return
      }
      return article.author.following
        ? api.unfollowProfile(token, article.author.username)
        : api.followProfile(token, article.author.username)
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['article', slug] })
    },
  })

  const commentMutation = useMutation({
    mutationFn: async () => {
      if (!token) {
        throw new Error('Missing token')
      }
      return api.addComment(token, slug, commentBody)
    },
    onSuccess: async () => {
      setCommentBody('')
      await queryClient.invalidateQueries({ queryKey: ['comments', slug] })
    },
    onError: (error) => {
      if (error instanceof ApiError) {
        setErrors(mapErrors(error.payload, t))
      }
    },
  })

  const deleteCommentMutation = useMutation({
    mutationFn: async (commentId: number) => {
      if (!token) {
        return
      }
      return api.deleteComment(token, slug, commentId)
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['comments', slug] })
    },
  })

  const deleteArticleMutation = useMutation({
    mutationFn: async () => {
      if (!token || !article) {
        return
      }
      return api.deleteArticle(token, article.slug)
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['articles'] })
      void navigate('/')
    },
  })

  if (!article) {
    return <div className="container page">Loading...</div>
  }

  const isAuthor = user?.username === article.author.username

  return (
    <>
      <div className="article-page">
        <div className="banner">
          <div className="container">
            <h1>{article.title}</h1>
            <div className="article-meta">
              {article.author.image ? <img src={article.author.image} alt={article.author.username} /> : null}
              <div className="info">
                <Link className="author" to={`/profile/${article.author.username}`}>
                  {article.author.username}
                </Link>
                <span className="date">{new Date(article.createdAt).toLocaleDateString()}</span>
              </div>
              {isAuthor ? (
                <>
                  <Link className="btn btn-outline-secondary btn-sm" to={`/editor/${article.slug}`}>
                    {t('editArticle')}
                  </Link>
                  <button className="btn btn-outline-danger btn-sm" type="button" onClick={() => deleteArticleMutation.mutate()}>
                    {t('deleteArticle')}
                  </button>
                </>
              ) : (
                <>
                  <button className="btn btn-sm btn-outline-secondary" type="button" onClick={() => followMutation.mutate()}>
                    {article.author.following ? t('unfollow', { username: article.author.username }) : t('follow', { username: article.author.username })}
                  </button>
                  <button className="btn btn-sm btn-outline-primary" type="button" onClick={() => favoriteMutation.mutate()}>
                    {article.favorited ? t('unfavorite') : t('favorite')} ({article.favoritesCount})
                  </button>
                </>
              )}
            </div>
          </div>
        </div>

        <div className="container page">
          <div className="row article-content">
            <div className="col-md-12" dangerouslySetInnerHTML={{ __html: articleHtml }} />
          </div>

          <hr />
          <div className="article-actions"></div>

          <div className="row">
            <div className="col-xs-12 col-md-8 offset-md-2">
              <ErrorList errors={errors} />
              {user ? (
                <form
                  className="card comment-form"
                  onSubmit={(event) => {
                    event.preventDefault()
                    setErrors([])
                    commentMutation.mutate()
                  }}
                >
                  <div className="card-block">
                    <textarea
                      className="form-control"
                      placeholder={t('articleComments')}
                      rows={3}
                      value={commentBody}
                      onChange={(event) => setCommentBody(event.target.value)}
                    />
                  </div>
                  <div className="card-footer">
                    {user.image ? <img className="comment-author-img" src={user.image} alt={user.username} /> : null}
                    <button className="btn btn-sm btn-primary" type="submit">
                      {t('postComment')}
                    </button>
                  </div>
                </form>
              ) : (
                <p>
                  <Link to="/login">{t('signIn')}</Link> / <Link to="/register">{t('signUp')}</Link>
                </p>
              )}

              {commentsQuery.data?.comments.map((comment) => (
                <div className="card" key={comment.id}>
                  <div className="card-block">
                    <p className="card-text">{comment.body}</p>
                  </div>
                  <div className="card-footer">
                    <Link className="comment-author" to={`/profile/${comment.author.username}`}>
                      {comment.author.username}
                    </Link>
                    <span className="date-posted">{new Date(comment.createdAt).toLocaleDateString()}</span>
                    {user?.username === comment.author.username ? (
                      <button className="mod-options" type="button" onClick={() => deleteCommentMutation.mutate(comment.id)}>
                        <i className="ion-trash-a"></i>
                      </button>
                    ) : null}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </>
  )
}
