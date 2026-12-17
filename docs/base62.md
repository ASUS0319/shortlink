# base62 编码

首先看编码与跳转过程
编码：编号（10000）->写成短码（0002bI）->存库
跳转：取到短码 ->直接查库->拿到网址
代码
```go
// Package base62 提供 base62 编解码，用于把自增 ID 转成短码。  
//  
// 为什么不直接用十进制？因为 base62 的字符集是 [0-9A-Za-z]，  
// 每一位能表示 62 种状态，比十六进制（16）和十进制（10）都短。  
// 6 位 base62 能表示 62^6 ≈ 568 亿个短码，足够撑很久。  
package base62  
  
import (  
    "errors"  
    "math")  
  
// Alphabet 是 base62 字符表。顺序一旦确定就不能改，  
// 否则线上已生成的短码会全部解码错误。  
const Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"  
  
// base 是进制数，用 int64 避免后续运算反复转换。  
const base = int64(len(Alphabet))  
  
// MaxEncodedLen 是 int64 用 base62 表示所需的最大字符数。  
// 62^10 ≈ 8.39e17 < MaxInt64 ≈ 9.22e18 < 62^11，所以最多 11 位。  
const MaxEncodedLen = 11  
  
var (  
    // ErrNegative 表示传入了负数。  
    ErrNegative = errors.New("base62: 不支持负数")  
    // ErrEmpty 表示传入了空字符串。  
    ErrEmpty = errors.New("base62: 空字符串")  
    // ErrInvalidChar 表示字符串中包含字符表以外的字符。  
    ErrInvalidChar = errors.New("base62: 包含非法字符")  
    // ErrOverflow 表示解码结果超出 int64 范围。  
    ErrOverflow = errors.New("base62: 数值溢出")  
)  
  
// decodeTable 把 ASCII 字节映射成 base62 的值，非法字符为 -1。  
// 用查表替代 strings.IndexByte，解码是 O(1) 而不是 O(62)。  
// 建表初始化，  
var decodeTable = func() [256]int8 {  
    var t [256]int8  
    for i := range t {  
       t[i] = -1  
    }  
    for i := 0; i < len(Alphabet); i++ {  
       t[Alphabet[i]] = int8(i)  
    }  
    return t  
}()  
  
// Encode 把非负整数编码成 base62 字符串。  
//  
// 注意：Encode(0) 返回 "0"，Encode(62) 返回 "10"，  
// 编码结果不带前导零。  
func Encode(n int64) (string, error) {  
    if n < 0 {  
       return "", ErrNegative  
    }  
    if n == 0 {  
       return Alphabet[:1], nil  
    }  
  
    // 倒着填缓冲区，最后再截取，避免 reverse 一次数组。  
    var buf [MaxEncodedLen]byte  
    i := len(buf)  
    for n > 0 {  
       i--  
       buf[i] = Alphabet[n%base]  
       n /= base  
    }  
    return string(buf[i:]), nil  
}  
  
// Decode 把 base62 字符串还原成整数。  
//  
// 允许前导零，比如 "000010" 和 "10" 都解码成 62。  
func Decode(s string) (int64, error) {  
    if s == "" {  
       return 0, ErrEmpty  
    }  
    if len(s) > MaxEncodedLen {  
       return 0, ErrOverflow  
    }  
  
    var n int64  
    for i := 0; i < len(s); i++ {  
       v := decodeTable[s[i]]  
       if v < 0 {  
          return 0, ErrInvalidChar  
       }  
       // 累加前先判溢出：要求 n*base+v <= MaxInt64。  
       if n > (math.MaxInt64-int64(v))/base {  
          return 0, ErrOverflow  
       }  
       n = n*base + int64(v)  
    }  
    return n, nil  
}
```
## 代码分析
下面对函数decodetable,encode,decode进行分析举例

### decodeTable
```go
// decodeTable 把 ASCII 字节映射成 base62 的值，非法字符为 -1。  
// 用查表替代 strings.IndexByte，解码是 O(1) 而不是 O(62)。  
// 建表初始化
var decodeTable = func() [256]int8 {  
    var t [256]int8  //一个字节的取值就是0·255，确保输入任何数值都能直接当下标，不用越界检查
    for i := range t {  
       t[i] = -1  
    }  
    for i := 0; i < len(Alphabet); i++ {  
       t[Alphabet[i]] = int8(i) //将i转化为int8类型（一字节） 
    }  
    return t  
}()  //此"()"是指立即调用函数，返回t
```
decodeTable初始化，是个匿名函数，最后的结果就是将
==下标变为ASCII码==
==值变为Alphabet中对应字符的排序==
最后得到的表t如下
![](assets/decode-table.png)

### encode(编码)
```go
func Encode(n int64) (string, error) {  
    if n < 0 {  
       return "", ErrNegative  
    }  
    if n == 0 {  
       return Alphabet[:1], nil  
    }  
  
    // 倒着填缓冲区，最后再截取，避免 reverse 一次数组。  
    var buf [MaxEncodedLen]byte  
    i := len(buf)  
    for n > 0 {  
       i--  
       buf[i] = Alphabet[n%base]  
       n /= base  
    }  
    return string(buf[i:]), nil  
}  
```
代码没有难点，看一下编码过程
```go
 i := len(buf)  
    for n > 0 {  
       i--  
       buf[i] = Alphabet[n%base]  
       ~~~~
    }  
    return string(buf[i:]), nil  
```
用i接受短码长度最大值，通过buf[i]实现从**最大值向最小值方向填装短码**，这样就避免了普通方法最后还要将短码倒转这一步
以计数码10000为例，
10000/62=161 余18， Alphabet[18] =I   buf[10]=I
161/62=2 余37，Alphabet[37] =b        buf[9]=b
2/62=0 余2，Alphabet[2] =2            buf[8]=2
这样填装后
```
buf=[.......2bI]
```
可将
```go
n /= base
```
看成移位，编码时就是由长变短，由低位向高位移动。
         解码则相反，由短变长，由高位向低位移动。
举个10进制的例子
         编码：
	           123/10=12 - 3
	           12/10=1 - 2
	           1/10=0 -1
		 解码：
			   0\*10+1=1
			   1\*10+2=12
			   12\*10+3=123
题中只不过是把10进制换为62进制

###  Decode(解码)
```go
func Decode(s string) (int64, error) {  
    if s == "" {  
       return 0, ErrEmpty  
    }  
    if len(s) > MaxEncodedLen {  
       return 0, ErrOverflow  
    }  
  
    var n int64  
    for i := 0; i < len(s); i++ {  
       v := decodeTable[s[i]] //s[i] =i的ASCII码
       if v < 0 {  
          return 0, ErrInvalidChar  
       }  
       // 累加前先判溢出：要求 n*base+v <= MaxInt64。  
       if n > (math.MaxInt64-int64(v))/base {  
          return 0, ErrOverflow  
       }  
       n = n*base + int64(v)  
    }  
    return n, nil  
}
```



