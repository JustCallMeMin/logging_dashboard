import { useState, useEffect } from 'react'
import axios from 'axios'
import {
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts'
import './StatsDashboard.css'

interface LogStats {
  total_logs: number
  by_level: Record<string, number>
  by_service: Record<string, number>
  error_rate: number
  time_range: {
    from: string
    to: string
  }
}

interface StatsDashboardProps {
  serviceFilter: string
  levelFilter: string
}

const COLORS = ['#4fc3f7', '#66bb6a', '#ffa726', '#ef5350']

function StatsDashboard({ serviceFilter, levelFilter }: StatsDashboardProps) {
  const [stats, setStats] = useState<LogStats | null>(null)
  const [timeframe, setTimeframe] = useState('24h') // Default to 24h to show more data

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const params = new URLSearchParams()
        params.append('timeframe', timeframe)
        if (serviceFilter) params.append('service', serviceFilter)
        if (levelFilter) params.append('level', levelFilter)
        
        const response = await axios.get<LogStats>(
          `http://localhost:8080/api/v1/logs/stats?${params.toString()}`
        )
        setStats(response.data)
        console.log('Stats fetched:', response.data)
      } catch (error) {
        console.error('Failed to fetch stats:', error)
        if (axios.isAxiosError(error)) {
          console.error('Response:', error.response?.data)
          console.error('Status:', error.response?.status)
        }
      }
    }

    fetchStats()
    const interval = setInterval(fetchStats, 5000)
    return () => clearInterval(interval)
  }, [timeframe, serviceFilter, levelFilter])

  if (!stats) {
    return (
      <div className="stats-dashboard">
        <div className="loading">Loading statistics...</div>
      </div>
    )
  }

  // Filter level data if level filter is active
  const levelData = Object.entries(stats.by_level)
    .filter(([name]) => !levelFilter || name.toLowerCase() === levelFilter.toLowerCase())
    .map(([name, value]) => ({
      name: name.toUpperCase(),
      value,
    }))

  // Filter service data if service filter is active
  const serviceData = Object.entries(stats.by_service)
    .filter(([name]) => !serviceFilter || name.toLowerCase() === serviceFilter.toLowerCase())
    .map(([name, value]) => ({ name, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 10)

  return (
    <div className="stats-dashboard">
      <div className="stats-header">
        <h3>Statistics</h3>
        <select
          value={timeframe}
          onChange={(e) => setTimeframe(e.target.value)}
          className="timeframe-select"
        >
          <option value="1h">Last Hour</option>
          <option value="6h">Last 6 Hours</option>
          <option value="24h">Last 24 Hours</option>
          <option value="7d">Last 7 Days</option>
        </select>
      </div>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-label">Total Logs</div>
          <div className="stat-value">{stats.total_logs.toLocaleString()}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Error Rate</div>
          <div className="stat-value">{(stats.error_rate * 100).toFixed(2)}%</div>
        </div>
      </div>

      <div className="charts-grid">
        <div className="chart-container">
          <h4>Logs by Level</h4>
          <ResponsiveContainer width="100%" height={200}>
            <PieChart>
              <Pie
                data={levelData}
                cx="50%"
                cy="50%"
                labelLine={false}
                label={({ name, percent }) =>
                  `${name}: ${(percent * 100).toFixed(0)}%`
                }
                outerRadius={80}
                fill="#8884d8"
                dataKey="value"
              >
                {levelData.map((entry, index) => (
                  <Cell
                    key={`cell-${index}`}
                    fill={COLORS[index % COLORS.length]}
                  />
                ))}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
        </div>

        <div className="chart-container">
          <h4>Logs by Service (Top 10)</h4>
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={serviceData}>
              <CartesianGrid strokeDasharray="3 3" stroke="#2a2f4a" />
              <XAxis dataKey="name" stroke="#b0b0b0" />
              <YAxis stroke="#b0b0b0" />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#1a1f3a',
                  border: '1px solid #2a2f4a',
                  color: '#e0e0e0',
                }}
              />
              <Bar dataKey="value" fill="#4fc3f7" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>
    </div>
  )
}

export default StatsDashboard

