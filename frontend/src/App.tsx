import { useState, useEffect } from 'react'
import LogStream from './components/LogStream'
import StatsDashboard from './components/StatsDashboard'
import LogSubmitter from './components/LogSubmitter'
import FilterBar from './components/FilterBar'
import './App.css'

export interface LogEntry {
  id: string
  timestamp: string
  level: string
  service: string
  message: string
  metadata?: Record<string, string>
}

function App() {
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [serviceFilter, setServiceFilter] = useState('')
  const [levelFilter, setLevelFilter] = useState('')
  const [maxLogs, setMaxLogs] = useState(100)

  return (
    <div className="app">
      <header className="app-header">
        <h1>Real-time Logging Dashboard</h1>
        <div className="header-controls">
          <label>
            Max Logs:
            <input
              type="number"
              value={maxLogs}
              onChange={(e) => setMaxLogs(parseInt(e.target.value) || 100)}
              min={10}
              max={1000}
            />
          </label>
        </div>
      </header>

      <div className="app-content">
        <div className="left-panel">
          <FilterBar
            serviceFilter={serviceFilter}
            levelFilter={levelFilter}
            onServiceChange={setServiceFilter}
            onLevelChange={setLevelFilter}
          />
          <LogSubmitter />
        </div>

        <div className="main-panel">
          <StatsDashboard serviceFilter={serviceFilter} levelFilter={levelFilter} />
          <LogStream
            logs={logs}
            setLogs={setLogs}
            serviceFilter={serviceFilter}
            levelFilter={levelFilter}
            maxLogs={maxLogs}
          />
        </div>
      </div>
    </div>
  )
}

export default App

