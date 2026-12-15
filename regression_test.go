package main
import "testing"
func TestTinyUnreachable(t *testing.T){a:=Decision{"A",[]float64{1,1}};b:=Decision{"B",[]float64{0,0}};if _,_,e:=MinimumChange(a,b,[]float64{1e-13,1e-13},[]Range{{0,1e-13},{1e-13,1e-13}});e==nil{t.Fatal("unreachable boundary accepted")}}
