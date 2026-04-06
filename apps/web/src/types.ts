export type Nullable<T> = T | null

export interface Profile {
  username: string
  bio: string
  image: Nullable<string>
  following: boolean
}

export interface User {
  email: string
  token: string
  username: string
  bio: string
  image: Nullable<string>
}

export interface ArticlePreview {
  slug: string
  title: string
  description: string
  tagList: string[]
  createdAt: string
  updatedAt: string
  favorited: boolean
  favoritesCount: number
  author: Profile
}

export interface ArticleDetail extends ArticlePreview {
  body: string
}

export interface Comment {
  id: number
  createdAt: string
  updatedAt: string
  body: string
  author: Profile
}

export interface ArticlesResponse {
  articles: ArticlePreview[]
  articlesCount: number
}

export interface TagsResponse {
  tags: string[]
}

export interface UserResponse {
  user: User
}

export interface ProfileResponse {
  profile: Profile
}

export interface ArticleResponse {
  article: ArticleDetail
}

export interface CommentResponse {
  comment: Comment
}

export interface CommentsResponse {
  comments: Comment[]
}

export interface ApiErrorPayload {
  errors: Record<string, string[]>
}

export interface ArticleInput {
  title: string
  description: string
  body: string
  tagList: string[]
}
