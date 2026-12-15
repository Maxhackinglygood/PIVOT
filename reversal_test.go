package main
import("testing";"math")
func TestMinimumChange(t *testing.T){a:=Decision{"A",[]float64{8,3}};b:=Decision{"B",[]float64{4,7}};w:=[]float64{2,1};r,c,e:=MinimumChange(a,b,w,[]Range{{2,3},{1,3}});if e!=nil||math.Abs(c-1)>1e-10||r[1]!=2||w[1]!=1{t.Fatal(r,c,e)}}
func TestUnreachable(t *testing.T){a:=Decision{"A",[]float64{2}};b:=Decision{"B",[]float64{1}};if _,_,e:=MinimumChange(a,b,[]float64{2},[]Range{{1,3}});e==nil{t.Fatal("expected unreachable")}}
