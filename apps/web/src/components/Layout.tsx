import { useTranslation } from 'react-i18next'
import { NavLink, Outlet, Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

function LanguageSwitcher() {
  const { i18n, t } = useTranslation()

  return (
    <div className="lang-switcher">
      <button className="btn btn-sm btn-outline-secondary" type="button" onClick={() => void i18n.changeLanguage('en')}>
        {t('languageEnglish')}
      </button>
      <button className="btn btn-sm btn-outline-secondary" type="button" onClick={() => void i18n.changeLanguage('zh')}>
        {t('languageChinese')}
      </button>
    </div>
  )
}

export function Layout() {
  const { t } = useTranslation()
  const { user } = useAuth()

  return (
    <>
      <nav className="navbar navbar-light">
        <div className="container">
          <Link className="navbar-brand" to="/">
            {t('appName')}
          </Link>
          <div className="nav-tools">
            <LanguageSwitcher />
            <ul className="nav navbar-nav pull-xs-right">
              <li className="nav-item">
                <NavLink className="nav-link" to="/">
                  {t('home')}
                </NavLink>
              </li>
              {user ? (
                <>
                  <li className="nav-item">
                    <NavLink className="nav-link" to="/editor">
                      <i className="ion-compose"></i>&nbsp;{t('newArticle')}
                    </NavLink>
                  </li>
                  <li className="nav-item">
                    <NavLink className="nav-link" to="/settings">
                      <i className="ion-gear-a"></i>&nbsp;{t('settings')}
                    </NavLink>
                  </li>
                  <li className="nav-item">
                    <NavLink className="nav-link" to={`/profile/${user.username}`}>
                      {user.image ? <img className="user-pic" src={user.image} alt={user.username} /> : null}
                      {user.username}
                    </NavLink>
                  </li>
                </>
              ) : (
                <>
                  <li className="nav-item">
                    <NavLink className="nav-link" to="/login">
                      {t('signIn')}
                    </NavLink>
                  </li>
                  <li className="nav-item">
                    <NavLink className="nav-link" to="/register">
                      {t('signUp')}
                    </NavLink>
                  </li>
                </>
              )}
            </ul>
          </div>
        </div>
      </nav>

      <Outlet />

      <footer>
        <div className="container">
          <Link className="logo-font" to="/">
            {t('appName')}
          </Link>
          <span className="attribution">An interactive learning project from Thinkster. Code &amp; design licensed under MIT.</span>
        </div>
      </footer>
    </>
  )
}
