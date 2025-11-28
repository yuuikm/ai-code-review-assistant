function StatCard({ title, value, icon, subtitle, highlight = false, trend, trendUp }) {
    return (
        <div className={`
      relative overflow-hidden rounded-xl p-6 
      ${highlight
                ? 'bg-gradient-to-br from-blue-600/20 to-cyan-600/20 border-2 border-blue-500/50'
                : 'bg-gray-800/50 border border-gray-700'
            }
      backdrop-blur-lg hover:scale-105 transition-transform duration-300
    `}>
            <div className="flex items-center justify-between">
                <div className="flex-1">
                    <p className="text-sm font-medium text-gray-400 mb-1">{title}</p>
                    <p className={`text-3xl font-bold ${highlight ? 'text-yellow-400' : 'text-white'}`}>
                        {value}
                    </p>
                    {subtitle && (
                        <p className="text-xs text-gray-500 mt-1">{subtitle}</p>
                    )}
                    {trend && (
                        <p className={`text-sm mt-2 ${trendUp ? 'text-green-400' : 'text-red-400'}`}>
                            {trend} from last week
                        </p>
                    )}
                </div>
                <div className="text-4xl opacity-60">
                    {icon}
                </div>
            </div>
        </div>
    )
}

export default StatCard
