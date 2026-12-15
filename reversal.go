package main

import (
 "fmt"
 "math"
 "sort"
)

type adjustment struct { index int; gain, capacity float64 }

// MinimumChange finds a minimum L1 weight adjustment that makes b tie or beat a.
// Bounds are independent closed intervals. A strict reversal may require further movement.
func MinimumChange(a,b Decision,w []float64,bounds []Range)([]float64,float64,error){
 sa,e:=Score(a,w);if e!=nil{return nil,0,e};sb,e:=Score(b,w);if e!=nil{return nil,0,e}
 if len(bounds)!=len(w){return nil,0,fmt.Errorf("dimension mismatch")}
 if _,_,e=GapRange(a,b,bounds);e!=nil{return nil,0,e}
 result:=append([]float64(nil),w...); options:=make([]adjustment,0,len(w))
 for i,r:=range bounds{if w[i]<r.Min||w[i]>r.Max{return nil,0,fmt.Errorf("weight outside bounds")};g:=b.Values[i]-a.Values[i];c:=r.Max-w[i];if g<0{c=w[i]-r.Min};if math.IsInf(c,0)||math.IsInf(g,0){return nil,0,fmt.Errorf("overflow")};if g!=0&&c>0{options=append(options,adjustment{i,g,c})}}
 need:=sa-sb;if math.IsInf(need,0){return nil,0,fmt.Errorf("gap overflow")};if need<=0{return result,0,nil}
 sort.SliceStable(options,func(i,j int)bool{return math.Abs(options[i].gain)>math.Abs(options[j].gain)})
 cost:=0.0
 for _,o:=range options{amount:=math.Min(o.capacity,need/math.Abs(o.gain));result[o.index]+=math.Copysign(amount,o.gain);cost+=amount;need-=amount*math.Abs(o.gain);if need<=1e-12*math.Max(1,math.Abs(sa-sb)){return result,cost,nil}}
 return nil,0,fmt.Errorf("boundary unreachable within bounds")
}
