import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import App from './App'
import i18n from './lib/i18n'

const feedPayload = {
  articles: [
    {
      slug: 'how-to-train-your-dragon',
      title: 'How to train your dragon',
      description: 'Ever wonder how?',
      tagList: ['dragons'],
      createdAt: '2026-04-05T12:00:00.000Z',
      updatedAt: '2026-04-05T12:00:00.000Z',
      favorited: false,
      favoritesCount: 0,
      author: {
        username: 'alice',
        bio: 'Dragon trainer',
        image: null,
        following: false,
      },
    },
  ],
  articlesCount: 1,
}

beforeEach(() => {
  window.localStorage.clear()
  window.location.hash = '#/'
  void i18n.changeLanguage('en')
  vi.restoreAllMocks()
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === 'string' ? input : input.toString()

      if (url.includes('/articles?') && (!init || init.method === undefined)) {
        return new Response(JSON.stringify(feedPayload), { status: 200 })
      }

      if (url.endsWith('/tags')) {
        return new Response(JSON.stringify({ tags: ['dragons', 'training'] }), { status: 200 })
      }

      if (url.endsWith('/users/login')) {
        return new Response(
          JSON.stringify({
            user: {
              email: 'alice@example.com',
              token: 'jwt-token',
              username: 'alice',
              bio: 'Dragon trainer',
              image: null,
            },
          }),
          { status: 200 },
        )
      }

      if (url.endsWith('/user')) {
        return new Response(
          JSON.stringify({
            user: {
              email: 'alice@example.com',
              token: 'jwt-token',
              username: 'alice',
              bio: 'Dragon trainer',
              image: null,
            },
          }),
          { status: 200 },
        )
      }

      if (url.includes('/articles/how-to-train-your-dragon/comments')) {
        return new Response(JSON.stringify({ comments: [] }), { status: 200 })
      }

      if (url.includes('/articles/how-to-train-your-dragon')) {
        return new Response(
          JSON.stringify({
            article: {
              ...feedPayload.articles[0],
              body: 'Very carefully.',
            },
          }),
          { status: 200 },
        )
      }

      return new Response(JSON.stringify({ errors: { body: ['not mocked'] } }), { status: 500 })
    }),
  )
})

it('renders the home feed with official navigation and tags', async () => {
  render(<App />)

  expect(screen.getByRole('link', { name: 'Home' })).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Sign in' })).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Sign up' })).toBeInTheDocument()

  expect(await screen.findByText('How to train your dragon')).toBeInTheDocument()
  expect(screen.getAllByText('dragons')).toHaveLength(2)
})

it('switches the interface language to Chinese', async () => {
  const user = userEvent.setup()
  render(<App />)

  await user.click(await screen.findByRole('button', { name: '中文' }))

  await waitFor(() => {
    expect(screen.getByRole('link', { name: '首页' })).toBeInTheDocument()
  })
  expect(screen.getByRole('link', { name: '登录' })).toBeInTheDocument()
  expect(screen.getByText('知识分享的地方。')).toBeInTheDocument()
})

it('logs in and persists the authenticated navigation state', async () => {
  const user = userEvent.setup()
  window.location.hash = '#/login'
  render(<App />)

  await user.type(screen.getByLabelText('Email'), 'alice@example.com')
  await user.type(screen.getByLabelText('Password'), 'secret123')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))

  await waitFor(() => {
    expect(screen.getByRole('link', { name: 'alice' })).toBeInTheDocument()
  })
  expect(window.localStorage.getItem('conduit.token')).toBe('jwt-token')
})

it('restores the authenticated navigation state after a refresh when a token is stored', async () => {
  window.localStorage.setItem('conduit.token', 'jwt-token')

  render(<App />)

  await waitFor(() => {
    expect(screen.getByRole('link', { name: 'alice' })).toBeInTheDocument()
  })
  expect(screen.queryByRole('link', { name: 'Sign in' })).not.toBeInTheDocument()
})
