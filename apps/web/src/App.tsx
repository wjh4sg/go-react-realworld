import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useState } from 'react'
import { HashRouter, Navigate, Route, Routes } from 'react-router-dom'
import './lib/i18n'
import './index.css'
import { Layout } from './components/Layout'
import { AuthProvider } from './context/AuthContext'
import { ArticlePage } from './pages/ArticlePage'
import { AuthPage } from './pages/AuthPage'
import { EditorPage } from './pages/EditorPage'
import { HomePage } from './pages/HomePage'
import { ProfilePage } from './pages/ProfilePage'
import { SettingsPage } from './pages/SettingsPage'

function App() {
  const [queryClient] = useState(() => new QueryClient())

  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <HashRouter>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<HomePage />} />
              <Route path="/login" element={<AuthPage mode="login" />} />
              <Route path="/register" element={<AuthPage mode="register" />} />
              <Route path="/settings" element={<SettingsPage />} />
              <Route path="/editor" element={<EditorPage />} />
              <Route path="/editor/:slug" element={<EditorPage />} />
              <Route path="/article/:slug" element={<ArticlePage />} />
              <Route path="/profile/:username" element={<ProfilePage mode="articles" />} />
              <Route path="/profile/:username/favorites" element={<ProfilePage mode="favorites" />} />
              <Route path="*" element={<Navigate replace to="/" />} />
            </Route>
          </Routes>
        </HashRouter>
      </AuthProvider>
    </QueryClientProvider>
  )
}

export default App
