import { Link } from 'react-router-dom'
import type { ArticlePreview } from '../types'

export function ArticleList({
  articles,
  emptyState,
}: {
  articles: ArticlePreview[]
  emptyState: string
}) {
  if (articles.length === 0) {
    return <div className="article-preview">{emptyState}</div>
  }

  return (
    <>
      {articles.map((article) => (
        <article className="article-preview" key={article.slug}>
          <div className="article-meta">
            {article.author.image ? <img src={article.author.image} alt={article.author.username} /> : null}
            <div className="info">
              <Link className="author" to={`/profile/${article.author.username}`}>
                {article.author.username}
              </Link>
              <span className="date">{new Date(article.createdAt).toLocaleDateString()}</span>
            </div>
            <div className="pull-xs-right">
              <span className="btn btn-outline-primary btn-sm">
                <i className="ion-heart"></i> {article.favoritesCount}
              </span>
            </div>
          </div>
          <Link className="preview-link" to={`/article/${article.slug}`}>
            <h1>{article.title}</h1>
            <p>{article.description}</p>
            <span>Read more...</span>
            <ul className="tag-list">
              {article.tagList.map((tag) => (
                <li className="tag-default tag-pill tag-outline" key={tag}>
                  {tag}
                </li>
              ))}
            </ul>
          </Link>
        </article>
      ))}
    </>
  )
}
