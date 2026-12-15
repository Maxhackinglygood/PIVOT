package main
import("fmt";"math";"sort")
type Ranked struct{Name string; Score float64}
func Rank(ds []Decision,w []float64)([]Ranked,error){if len(ds)==0{return nil,fmt.Errorf("no decisions")};r:=make([]Ranked,0,len(ds));seen:=map[string]bool{};for _,d:=range ds{if d.Name==""||seen[d.Name]{return nil,fmt.Errorf("invalid decision name")};seen[d.Name]=true;s,e:=Score(d,w);if e!=nil{return nil,e};r=append(r,Ranked{d.Name,s})};sort.Slice(r,func(i,j int)bool{if r[i].Score==r[j].Score{return r[i].Name<r[j].Name};return r[i].Score>r[j].Score});return r,nil}
type Range struct{ Min,Max float64 }
// GapRange computes exact extrema of a linear score difference over independent weight intervals.
func GapRange(a,b Decision,bounds []Range)(float64,float64,error){if len(bounds)==0||len(a.Values)!=len(bounds)||len(b.Values)!=len(bounds){return 0,0,fmt.Errorf("dimension mismatch")};lo,hi:=0.0,0.0;for i,r:=range bounds{if r.Min>r.Max{return 0,0,fmt.Errorf("invalid range")};d:=a.Values[i]-b.Values[i];x,y:=d*r.Min,d*r.Max;if math.IsNaN(x)||math.IsNaN(y)||math.IsInf(x,0)||math.IsInf(y,0){return 0,0,fmt.Errorf("nonfinite range")};lo+=math.Min(x,y);hi+=math.Max(x,y)};if math.IsInf(lo,0)||math.IsInf(hi,0)||math.IsNaN(lo)||math.IsNaN(hi){return 0,0,fmt.Errorf("nonfinite result")};return lo,hi,nil}
