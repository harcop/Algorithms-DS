package leetcode

import "sort"

// LeetCode #850 - Rectangle Area II
//
// Vertical edges sweep left to right, and overlapping vertical spans are counted once.
func rectangleArea(rectangles [][]int) int {
	const mod = int64(1_000_000_007)
	edges := make([]rectEdge, 0, len(rectangles)*2)
	for _, rect := range rectangles {
		edges = append(edges, rectEdge{rect[0], rect[1], rect[3], 1})
		edges = append(edges, rectEdge{rect[2], rect[1], rect[3], -1})
	}
	sort.Slice(edges, func(i, j int) bool { return edges[i].x < edges[j].x })
	var area int64
	prev := edges[0].x
	var spans []rectEdge
	for _, edge := range edges {
		area = (area + int64(coveredHeight(spans))*int64(edge.x-prev)) % mod
		spans = append(spans, edge)
		prev = edge.x
	}
	return int(area)
}

type rectEdge struct {
	x, y1, y2, sign int
}

func coveredHeight(spans []rectEdge) int {
	events := make([]yEvent, 0, len(spans)*2)
	for _, span := range spans {
		events = append(events, yEvent{span.y1, span.sign}, yEvent{span.y2, -span.sign})
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].y != events[j].y {
			return events[i].y < events[j].y
		}
		return events[i].sign > events[j].sign
	})
	height, cover, prev := 0, 0, 0
	for _, event := range events {
		if cover > 0 {
			height += event.y - prev
		}
		cover += event.sign
		prev = event.y
	}
	return height
}

type yEvent struct {
	y, sign int
}
