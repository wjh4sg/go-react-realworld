export function Pagination({
  total,
  limit,
  currentPage,
  onChange,
}: {
  total: number
  limit: number
  currentPage: number
  onChange: (page: number) => void
}) {
  const pageCount = Math.ceil(total / limit)
  if (pageCount <= 1) {
    return null
  }

  return (
    <nav>
      <ul className="pagination">
        {Array.from({ length: pageCount }).map((_, index) => {
          const page = index + 1
          return (
            <li key={page} className={`page-item ${page === currentPage ? 'active' : ''}`}>
              <button className="page-link" type="button" onClick={() => onChange(page)}>
                {page}
              </button>
            </li>
          )
        })}
      </ul>
    </nav>
  )
}
