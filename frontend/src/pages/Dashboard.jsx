import { useState, useEffect } from 'react'
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts'
import StatCard from '../components/StatCard'
import MetricsCard from '../components/MetricsCard'

const COLORS = ['#ef4444', '#f59e0b', '#22c55e', '#0ea5e9']

function Dashboard() {
    const [metrics, setMetrics] = useState(null)
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        fetchMetrics()
        const interval = setInterval(fetchMetrics, 30000) // Refresh every 30 seconds
        return () => clearInterval(interval)
    }, [])

    const fetchMetrics = async () => {
        try {
            const response = await fetch('/api/v1/metrics')
            const data = await response.json()
            setMetrics(data)
            setLoading(false)
        } catch (error) {
            console.error('Failed to fetch metrics:', error)
            setLoading(false)
        }
    }

    if (loading) {
        return (
            <div className="flex items-center justify-center min-h-screen">
                <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
            </div>
        )
    }

    const categoryData = metrics?.issues_by_category
        ? Object.entries(metrics.issues_by_category).map(([name, value]) => ({
            name: name.charAt(0).toUpperCase() + name.slice(1),
            value
        }))
        : []

    const severityData = metrics?.issues_by_severity
        ? Object.entries(metrics.issues_by_severity).map(([name, value]) => ({
            name: name.charAt(0).toUpperCase() + name.slice(1),
            value
        }))
        : []

    return (
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
            {/* Hero Stats */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
                <StatCard
                    title="MRs Reviewed"
                    value={metrics?.total_mrs_reviewed || 0}
                    icon="📊"
                    trend="+12%"
                    trendUp={true}
                />
                <StatCard
                    title="Time Saved"
                    value={`${(metrics?.hours_saved || 0).toFixed(1)} hrs`}
                    icon="⏱️"
                    subtitle="Developer hours"
                    trend="+8%"
                    trendUp={true}
                />
                <StatCard
                    title="Money Saved"
                    value={`$${(metrics?.money_saved_usd || 0).toFixed(0)}`}
                    icon="💰"
                    subtitle="Estimated savings"
                    highlight={true}
                />
                <StatCard
                    title="Issues Found"
                    value={metrics?.total_issues_found || 0}
                    icon="🔍"
                    subtitle="Potential bugs"
                />
            </div>

            {/* Charts Row */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
                {/* Issues by Category */}
                <MetricsCard title="Issues by Category">
                    {categoryData.length > 0 ? (
                        <ResponsiveContainer width="100%" height={250}>
                            <BarChart data={categoryData}>
                                <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                                <XAxis dataKey="name" stroke="#9ca3af" />
                                <YAxis stroke="#9ca3af" />
                                <Tooltip
                                    contentStyle={{
                                        backgroundColor: '#1f2937',
                                        border: '1px solid #374151',
                                        borderRadius: '0.5rem'
                                    }}
                                />
                                <Bar dataKey="value" fill="#0ea5e9" radius={[8, 8, 0, 0]} />
                            </BarChart>
                        </ResponsiveContainer>
                    ) : (
                        <div className="flex items-center justify-center h-64 text-gray-500">
                            No data yet
                        </div>
                    )}
                </MetricsCard>

                {/* Issues by Severity */}
                <MetricsCard title="Issues by Severity">
                    {severityData.length > 0 ? (
                        <ResponsiveContainer width="100%" height={250}>
                            <PieChart>
                                <Pie
                                    data={severityData}
                                    cx="50%"
                                    cy="50%"
                                    labelLine={false}
                                    label={({ name, percent }) => `${name}: ${(percent * 100).toFixed(0)}%`}
                                    outerRadius={80}
                                    fill="#8884d8"
                                    dataKey="value"
                                >
                                    {severityData.map((entry, index) => (
                                        <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                                    ))}
                                </Pie>
                                <Tooltip
                                    contentStyle={{
                                        backgroundColor: '#1f2937',
                                        border: '1px solid #374151',
                                        borderRadius: '0.5rem'
                                    }}
                                />
                            </PieChart>
                        </ResponsiveContainer>
                    ) : (
                        <div className="flex items-center justify-center h-64 text-gray-500">
                            No data yet
                        </div>
                    )}
                </MetricsCard>
            </div>

            {/* Performance Metrics */}
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <MetricsCard title="Average Review Time">
                    <div className="flex items-center justify-center h-32">
                        <div className="text-center">
                            <div className="text-4xl font-bold text-blue-400">
                                {(metrics?.average_review_time_seconds || 0).toFixed(1)}s
                            </div>
                            <div className="text-sm text-gray-400 mt-2">Per merge request</div>
                        </div>
                    </div>
                </MetricsCard>

                <MetricsCard title="System Uptime">
                    <div className="flex items-center justify-center h-32">
                        <div className="text-center">
                            <div className="text-4xl font-bold text-green-400">
                                {((metrics?.uptime_seconds || 0) / 3600).toFixed(1)}h
                            </div>
                            <div className="text-sm text-gray-400 mt-2">Continuous operation</div>
                        </div>
                    </div>
                </MetricsCard>

                <MetricsCard title="ROI Impact">
                    <div className="flex items-center justify-center h-32">
                        <div className="text-center">
                            <div className="text-4xl font-bold text-yellow-400">
                                {metrics?.total_mrs_reviewed ?
                                    ((metrics.hours_saved / metrics.total_mrs_reviewed) * 60).toFixed(0)
                                    : 0}min
                            </div>
                            <div className="text-sm text-gray-400 mt-2">Saved per review</div>
                        </div>
                    </div>
                </MetricsCard>
            </div>

            {/* Instructions */}
            <div className="mt-8 bg-gray-800/50 backdrop-blur-lg border border-gray-700 rounded-xl p-6">
                <h3 className="text-lg font-semibold text-gray-200 mb-4">🚀 Getting Started</h3>
                <div className="space-y-2 text-sm text-gray-400">
                    <p>1. Configure your <code className="text-blue-400 bg-gray-900 px-2 py-1 rounded">.env</code> file with GitLab and LLM API credentials</p>
                    <p>2. Set up webhook in GitLab: Point to <code className="text-blue-400 bg-gray-900 px-2 py-1 rounded">http://your-server:8080/webhook/gitlab</code></p>
                    <p>3. Create or update a Merge Request to trigger automatic code review</p>
                    <p>4. Watch the metrics update in real-time as the AI reviews your code!</p>
                </div>
            </div>
        </div>
    )
}

export default Dashboard
