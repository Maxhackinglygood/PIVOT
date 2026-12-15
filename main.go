package main
import("fmt";"math")
type Decision struct { Name string; Values []float64 }
func Score(d Decision,w []float64)(float64,error){if len(w)==0||len(d.Values)!=len(w){return 0,fmt.Errorf("dimension mismatch")};s:=0.0;for i,x:=range w{v:=d.Values[i];if math.IsNaN(x)||math.IsInf(x,0)||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("nonfinite input")};s+=x*v};if math.IsInf(s,0)||math.IsNaN(s){return 0,fmt.Errorf("nonfinite score")};return s,nil}
// Boundary returns the change in one weight required to tie two decisions.
func Boundary(a,b Decision,w []float64,k int)(float64,error){sa,e:=Score(a,w);if e!=nil{return 0,e};sb,e:=Score(b,w);if e!=nil{return 0,e};if k<0||k>=len(w){return 0,fmt.Errorf("invalid index")};slope:=a.Values[k]-b.Values[k];if slope==0{return 0,fmt.Errorf("no unique boundary")};delta:=(sb-sa)/slope;if math.IsNaN(delta)||math.IsInf(delta,0){return 0,fmt.Errorf("nonfinite boundary")};return delta,nil}
func main(){a:=Decision{"A",[]float64{8,3}};b:=Decision{"B",[]float64{4,7}};d,e:=Boundary(a,b,[]float64{2,1},1);fmt.Println("Weight change to tie:",d,e)}
