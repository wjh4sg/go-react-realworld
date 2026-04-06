import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api } from '../lib/api'
import { ArticleList } from '../components/ArticleList'
import { Pagination } from '../components/Pagination'
import { useAuth } from '../context/AuthContext'

const pageSize = 10

export function HomePage() {
  const { t } = useTranslation()
  const { token, user } = useAuth()
  const [currentPage, setCurrentPage] = useState(1)
  const [selectedTag, setSelectedTag] = useState<string | null>(null)
  const [feedMode, setFeedMode] = useState<'global' | 'feed'>('global')

  const query = new URLSearchParams({
    limit: String(pageSize),
    offset: String((currentPage - 1) * pageSize),
  })
  if (selectedTag) {
    query.set('tag', selectedTag)
  }

  const articlesQuery = useQuery({
    queryKey: ['articles', feedMode, selectedTag, currentPage, user?.username],
    queryFn: () =>
      feedMode === 'feed' && token ? api.feedArticles(query, token) : api.listArticles(query, token ?? undefined),
  })

  const tagsQuery = useQuery({
    queryKey: ['tags'],
    queryFn: api.listTags,
  })

  return (
    <div className="home-page">
      <div className="banner">
        <div className="container">
          <h1 className="logo-font">{t('heroTitle')}</h1>
          <p>{t('heroSubtitle')}</p>
        </div>
      </div>

      <div className="container page">
        <div className="row">
          <div className="col-md-9">
            <div className="feed-toggle">
              <ul className="nav nav-pills outline-active">
                {user ? (
                  <li className="nav-item">
                    <button
                      className={`nav-link ${feedMode === 'feed' ? 'active' : ''}`}
                      type="button"
                      onClick={() => {
                        setFeedMode('feed')
                        setSelectedTag(null)
                        setCurrentPage(1)
                      }}
                    >
                      {t('yourFeed')}
                    </button>
                  </li>
                ) : null}
                <li className="nav-item">
                  <button
                    className={`nav-link ${feedMode === 'global' && !selectedTag ? 'active' : ''}`}
                    type="button"
                    onClick={() => {
                      setFeedMode('global')
                      setSelectedTag(null)
                      setCurrentPage(1)
                    }}
                  >
                    {t('globalFeed')}
                  </button>
                </li>
                {selectedTag ? (
                  <li className="nav-item">
                    <button className="nav-link active" type="button">
                      #{selectedTag}
                    </button>
                  </li>
                ) : null}
              </ul>
            </div>

            {articlesQuery.isLoading ? <div className="article-preview">Loading...</div> : null}
            <ArticleList articles={articlesQuery.data?.articles ?? []} emptyState={t('noArticles')} />
            <Pagination
              total={articlesQuery.data?.articlesCount ?? 0}
              limit={pageSize}
              currentPage={currentPage}
              onChange={setCurrentPage}
            />
          </div>

          <aside className="col-md-3">
            <div className="sidebar">
              <p>{t('popularTags')}</p>
              <div className="tag-list">
                {tagsQuery.data?.tags.map((tag) => (
                  <button
                    className="tag-pill tag-default"
                    key={tag}
                    type="button"
                    onClick={() => {
                      setFeedMode('global')
                      setSelectedTag(tag)
                      setCurrentPage(1)
                    }}
                  >
                    {tag}
                  </button>
                ))}
              </div>
            </div>
          </aside>
        </div>
      </div>
    </div>
  )
}
