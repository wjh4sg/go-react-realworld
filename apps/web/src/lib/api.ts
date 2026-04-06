import type {
  ApiErrorPayload,
  ArticleInput,
  ArticleResponse,
  ArticlesResponse,
  CommentResponse,
  CommentsResponse,
  ProfileResponse,
  TagsResponse,
  UserResponse,
} from '../types'

const apiBaseUrl = import.meta.env.VITE_API_URL ?? 'http://localhost:3000/api'

export class ApiError extends Error {
  payload: ApiErrorPayload
  status: number

  constructor(payload: ApiErrorPayload, status: number) {
    super('API Error')
    this.payload = payload
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit, token?: string): Promise<T> {
  const headers = new Headers(init?.headers)
  if (!headers.has('Content-Type') && init?.body) {
    headers.set('Content-Type', 'application/json')
  }
  if (token) {
    headers.set('Authorization', `Token ${token}`)
  }

  const response = await fetch(`${apiBaseUrl}${path}`, {
    ...init,
    headers,
  })

  if (!response.ok) {
    const payload = (await response.json().catch(() => ({
      errors: { body: ['Request failed'] },
    }))) as ApiErrorPayload
    throw new ApiError(payload, response.status)
  }

  if (response.status === 204) {
    return undefined as T
  }

  return (await response.json()) as T
}

export const api = {
  getCurrentUser(token: string) {
    return request<UserResponse>('/user', undefined, token)
  },
  login(email: string, password: string) {
    return request<UserResponse>('/users/login', {
      method: 'POST',
      body: JSON.stringify({ user: { email, password } }),
    })
  },
  register(username: string, email: string, password: string) {
    return request<UserResponse>('/users', {
      method: 'POST',
      body: JSON.stringify({ user: { username, email, password } }),
    })
  },
  updateUser(
    token: string,
    input: Partial<{ email: string; username: string; password: string; bio: string; image: string }>,
  ) {
    return request<UserResponse>(
      '/user',
      {
        method: 'PUT',
        body: JSON.stringify({ user: input }),
      },
      token,
    )
  },
  listArticles(query: URLSearchParams, token?: string) {
    return request<ArticlesResponse>(`/articles?${query.toString()}`, undefined, token)
  },
  feedArticles(query: URLSearchParams, token: string) {
    return request<ArticlesResponse>(`/articles/feed?${query.toString()}`, undefined, token)
  },
  getArticle(slug: string, token?: string) {
    return request<ArticleResponse>(`/articles/${slug}`, undefined, token)
  },
  createArticle(token: string, input: ArticleInput) {
    return request<ArticleResponse>(
      '/articles',
      {
        method: 'POST',
        body: JSON.stringify({ article: input }),
      },
      token,
    )
  },
  updateArticle(token: string, slug: string, input: Partial<ArticleInput>) {
    return request<ArticleResponse>(
      `/articles/${slug}`,
      {
        method: 'PUT',
        body: JSON.stringify({ article: input }),
      },
      token,
    )
  },
  deleteArticle(token: string, slug: string) {
    return request<void>(
      `/articles/${slug}`,
      {
        method: 'DELETE',
      },
      token,
    )
  },
  favoriteArticle(token: string, slug: string) {
    return request<ArticleResponse>(
      `/articles/${slug}/favorite`,
      {
        method: 'POST',
      },
      token,
    )
  },
  unfavoriteArticle(token: string, slug: string) {
    return request<ArticleResponse>(
      `/articles/${slug}/favorite`,
      {
        method: 'DELETE',
      },
      token,
    )
  },
  listComments(slug: string, token?: string) {
    return request<CommentsResponse>(`/articles/${slug}/comments`, undefined, token)
  },
  addComment(token: string, slug: string, body: string) {
    return request<CommentResponse>(
      `/articles/${slug}/comments`,
      {
        method: 'POST',
        body: JSON.stringify({ comment: { body } }),
      },
      token,
    )
  },
  deleteComment(token: string, slug: string, id: number) {
    return request<void>(
      `/articles/${slug}/comments/${id}`,
      {
        method: 'DELETE',
      },
      token,
    )
  },
  getProfile(username: string, token?: string) {
    return request<ProfileResponse>(`/profiles/${username}`, undefined, token)
  },
  followProfile(token: string, username: string) {
    return request<ProfileResponse>(
      `/profiles/${username}/follow`,
      {
        method: 'POST',
      },
      token,
    )
  },
  unfollowProfile(token: string, username: string) {
    return request<ProfileResponse>(
      `/profiles/${username}/follow`,
      {
        method: 'DELETE',
      },
      token,
    )
  },
  listTags() {
    return request<TagsResponse>('/tags')
  },
}
