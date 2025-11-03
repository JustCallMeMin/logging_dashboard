import './FilterBar.css'

interface FilterBarProps {
  serviceFilter: string
  levelFilter: string
  onServiceChange: (value: string) => void
  onLevelChange: (value: string) => void
}

function FilterBar({ serviceFilter, levelFilter, onServiceChange, onLevelChange }: FilterBarProps) {
  return (
    <div className="filter-bar">
      <h3>Filters</h3>
      <div className="filter-group">
        <label>Service:</label>
        <input
          type="text"
          placeholder="Filter by service..."
          value={serviceFilter}
          onChange={(e) => onServiceChange(e.target.value)}
        />
      </div>
      <div className="filter-group">
        <label>Level:</label>
        <select
          value={levelFilter}
          onChange={(e) => onLevelChange(e.target.value)}
        >
          <option value="">All Levels</option>
          <option value="debug">Debug</option>
          <option value="info">Info</option>
          <option value="warn">Warn</option>
          <option value="error">Error</option>
        </select>
      </div>
      {(serviceFilter || levelFilter) && (
        <button
          className="clear-filters"
          onClick={() => {
            onServiceChange('')
            onLevelChange('')
          }}
        >
          Clear Filters
        </button>
      )}
    </div>
  )
}

export default FilterBar

