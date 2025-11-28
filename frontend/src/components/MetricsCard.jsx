function MetricsCard({ title, children }) {
    return (
        <div className="bg-gray-800/50 backdrop-blur-lg border border-gray-700 rounded-xl p-6 hover:border-gray-600 transition-colors">
            <h3 className="text-lg font-semibold text-gray-200 mb-4">{title}</h3>
            {children}
        </div>
    )
}

export default MetricsCard
