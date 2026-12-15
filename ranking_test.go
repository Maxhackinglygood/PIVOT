package main
import "testing"
func TestGapRange(t *testing.T){a:=Decision{"A",[]float64{8,3}};b:=Decision{"B",[]float64{4,7}};lo,hi,e:=GapRange(a,b,[]Range{{1,2},{1,3}});if e!=nil||lo!=-8||hi!=4{t.Fatal(lo,hi,e)}}
func TestRankTie(t *testing.T){r,e:=Rank([]Decision{{"B",[]float64{1}},{"A",[]float64{1}}},[]float64{1});if e!=nil||r[0].Name!="A"{t.Fatal(r,e)}}
