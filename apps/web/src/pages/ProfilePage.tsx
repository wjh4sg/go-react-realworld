import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { ArticleList } from '../components/ArticleList'
import { Pagination } from '../components/Pagination'
import { useAuth } from '../context/AuthContext'
import { api } from '../lib/api'

const pageSize = 10

export function ProfilePage({ mode }: { mode: 'articles' | 'favorites' }) {
  const { username = '' } = useParams()
  const { token, user } = useAuth()
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [currentPage, setCurrentPage] = useState(1)

  const profileQuery = useQuery({
    queryKey: ['profile', username, user?.username],
    queryFn: () => api.getProfile(username, token ?? undefined),
  })

  const articlesQuery = useQuery({
    queryKey: ['profile-articles', username, mode, currentPage],
    queryFn: () => {
      const query = new URLSearchParams({
        limit: String(pageSize),
        offset: String((currentPage - 1) * pageSize),
      })
      if (mode === 'favorites') {
        query.set('favorited', username)
      } else {
        query.set('author', username)
      }
      return api.listArticles(query, token ?? undefined)
    },
  })

  const followMutation = useMutation({
    mutationFn: async () => {
      if (!token) {
        return
      }
      return profileQuery.data?.profile.following
        ? api.unfollowProfile(token, username)
        : api.followProfile(token, username)
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['profile', username] })
    },
  })

  const profile = profileQuery.data?.profile

  return (
    <div className="profile-page">
      <div className="user-info">
        <div className="container">
          <div className="row">
            <div className="col-xs-12 col-md-10 offset-md-1">
              {profile?.image ? <img className="user-img" src={profile.image} alt={profile.username} /> : null}
              <h4>{profile?.username}</h4>
              <p>{profile?.bio}</p>
              {user?.username !== profile?.username && token ? (
                <button className="btn btn-sm btn-outline-secondary action-btn" type="button" onClick={() => followMutation.mutate()}>
                  {profile?.following ? t('unfollow', { username }) : t('follow', { username })}
                </button>
              ) : null}
            </div>
          </div>
        </div>
      </div>

      <div className="container">
        <div className="row">
          <div className="col-xs-12 col-md-10 offset-md-1">
            <div className="articles-toggle">
              <ul className="nav nav-pills outline-active">
                <li className="nav-item">
                  <Link className={`nav-link ${mode === 'articles' ? 'active' : ''}`} to={`/profile/${username}`}>
                    {t('profileArticles')}
                  </Link>
                </li>
                <li className="nav-item">
                  <Link className={`nav-link ${mode === 'favorites' ? 'active' : ''}`} to={`/profile/${username}/favorites`}>
                    {t('profileFavorites')}
                  </Link>
                </li>
              </ul>
            </div>

            <ArticleList articles={articlesQuery.data?.articles ?? []} emptyState={t('noArticles')} />
            <Pagination
              total={articlesQuery.data?.articlesCount ?? 0}
              limit={pageSize}
              currentPage={currentPage}
              onChange={setCurrentPage}
            />
          </div>
        </div>
      </div>
    </div>
  )
}
