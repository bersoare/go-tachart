package types

type ChartType string

// Chart Type contains string representations of chart types.
const (
	ChartBar           ChartType = "bar"
	ChartBar3D         ChartType = "bar3D"
	ChartBoxPlot       ChartType = "boxplot"
	ChartCartesian3D   ChartType = "cartesian3D"
	ChartEffectScatter ChartType = "effectScatter"
	ChartFunnel        ChartType = "funnel"
	ChartGauge         ChartType = "gauge"
	ChartGeo           ChartType = "geo"
	ChartGraph         ChartType = "graph"
	ChartHeatMap       ChartType = "heatmap"
	ChartKline         ChartType = "candlestick"
	ChartLine          ChartType = "line"
	ChartLine3D        ChartType = "line3D"
	ChartLiquid        ChartType = "liquidFill"
	ChartMap           ChartType = "map"
	ChartParallel      ChartType = "parallel"
	ChartPie           ChartType = "pie"
	ChartRadar         ChartType = "radar"
	ChartSankey        ChartType = "sankey"
	ChartScatter       ChartType = "scatter"
	ChartScatter3D     ChartType = "scatter3D"
	ChartSurface3D     ChartType = "surface"
	ChartThemeRiver    ChartType = "themeRiver"
	ChartWordCloud     ChartType = "wordCloud"
	ChartTree          ChartType = "tree"
	ChartSunburst      ChartType = "sunburst"
)

type Chart interface {
	Type() ChartType
	Validate()
}
