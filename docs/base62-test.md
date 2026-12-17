# base62 编码测试

```go
package base62  
  
import (  
    "math"  
    "testing")  
  
// 核心性质：编码前和解码后必须是同一个数。  
func TestEncodeDecode(t *testing.T) {  
    cases := []int64{  
       0, 1, 61, 62, 1000, 10000, 1000000, 9876543210, math.MaxInt64,  
    }  
  
    for _, n := range cases {  
       s, err := Encode(n)  
       if err != nil {  
          t.Fatalf("Encode(%d) 出错: %v", n, err)  
       }  
  
       got, err := Decode(s)  
       if err != nil {  
          t.Fatalf("Decode(%q) 出错: %v", s, err)  
       }  
  
       if got != n {  
          t.Errorf("Encode(%d) = %q, 解码回来是 %d", n, s, got)  
       }  
    }  
}  
  
// 手算的已知值，用来锁死字符表顺序。  
// 如果有人改动了 Alphabet，这里会立刻失败。  
func TestEncodeKnown(t *testing.T) {  
    cases := []struct {  
       n    int64  
       want string  
    }{  
       {0, "0"},  
       {61, "z"},  
       {62, "10"},  
       {3844, "100"},  
       {10000, "2bI"},  
    }  
  
    for _, c := range cases {  
       got, err := Encode(c.n)  
       if err != nil {  
          t.Fatalf("Encode(%d) 出错: %v", c.n, err)  
       }  
       if got != c.want {  
          t.Errorf("Encode(%d) = %q, 期望 %q", c.n, got, c.want)  
       }  
    }  
}  
  
// 非法字符必须返回错误，不能 panic。  
// 因为 Decode 的输入来自 URL，完全由外部控制。  
func TestDecodeInvalid(t *testing.T) {  
    if _, err := Decode("ab-c"); err == nil {  
       t.Error(`Decode("ab-c") 应该报错`)  
    }  
}
```
测试结果
![](assets/base62-test-result.png)