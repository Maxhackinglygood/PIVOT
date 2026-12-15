package main
import("testing";"math")
func TestBoundary(t *testing.T){a:=Decision{"A",[]float64{8,3}};b:=Decision{"B",[]float64{4,7}};w:=[]float64{2,1};d,e:=Boundary(a,b,w,1);if e!=nil||d!=1{t.Fatal(d,e)};w[1]+=d;x,_:=Score(a,w);y,_:=Score(b,w);if math.Abs(x-y)>1e-10{t.Fatal(x,y)}}
func TestInvalid(t *testing.T){if _,e:=Score(Decision{"A",[]float64{1}},nil);e==nil{t.Fatal("expected error")}}
