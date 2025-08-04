
# 第一部分：课程笔记

## 第一章、项目介绍








## 第二章、网络基础

### 1. OSI七层网络协议

注意先后顺序，先有的OSI模型，然后有的TCP/IP模型，最后引出了TCP/IP协议栈


![[Pasted image 20250704105853.png|666]]


数据包从层级上来说是逐个包含的：
![[Pasted image 20250704111148.png|666]]


对于一个经典的HTTP协议数据包，有请求报文和响应报文

```http

GET / HTTP/1.1
Host: www.baidu.com
User-Agent: curl/7.55.1
Accept: */*

HTTP/1.1 200 OK
Accept-Ranges: bytes
Cache-Control: private, no-cache, no-store, proxy-revalidate, no-transform
Connection: keep-alive
Content-Length: 2381
Content-Type: text/html
```

对于websocker协议，底层使用的HTTP协议；首先使用HTTP协议完成连接，然后升级成Websocket协议，传输二进制数据流

```http
GET /chat HTTP/1.1
Host: server.example.com
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==...

HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
Sec-WebSocket-Protocol: chat
```


### 2. Tcpdump抓包和三次握手/四次挥手


三次握手连接：

![[Pasted image 20250704132317.png|666]]


四次回收关闭：
![[Pasted image 20250704132330.png|666]]


学习抓包分析：

先安装`tcpdump`工具，然后使用curl访问www.baidu.com

```bash
sudo tcpdump -n -S -i enp3s0 host www.baidu.com and tcp port 80

curl -i www.baidu.com
```

得到输出如下

![[Pasted image 20250704134400.png|888]]


所以这里面有完整的过程：三次握手包、数据传输包、四次回收包(按照顺序)如下

三次握手包：
+ \[S] seq 8509 (后四位，下同) ：SYN包
+ \[S.] seq 1847 ：SYN-ACK包
+ \[.] seq 1848： ACK包

数据传输包 （依次按顺序）：
+ \[P.] seq 8510：由客户端向服务端请求的数据包（如HTTP的GET请求），长度为77
+ \[.] ：由服务端向客户端发送的ACK包，表示请求已经接收到了
+ \[P.] ：由服务端向客户端发送的数据包，即返回的response，长度为1448（这是第一部分的数据）
+ \[.] ：表示客户端收到数据包
+ \[P.] ：服务端的完整数据包被拆分为一共三个包，这是第二个包（接收到后再拼接起来）
+ \[.]：接收完毕

 四次挥手包：
 + \[F.] seq 8587：客户端向服务端发送的finish包，表示客户端的数据已经发送完毕（此时服务端仍可发送数据）
	 + **客户端发送FIN只是关闭了自己的发送通道** ，但服务器需要发送数据（例如HTTP响应的剩余内容）
 + \[P.]：服务端又发送了第三部分的数据包给客户端
 + \[.] seq 201804629：ACK包，表示客户端已经收到服务端发送的第三个数据包（这不属于四次挥手的过程）
 + \[.] seq 8588(即为8587+1)：ACK包，表示服务端已经收到客户端的fin包
 + \[F.] seq 201804629：FIN包，服务端发送，表示服务端的数据已经发送完毕
 + \[.] seq 201804630(4629+1)：ACK包，客户端发送，表示客户端已经收到服务端的请求，即将断开连接 (这个包要**等待2MSL**)
 
### 3. MSL和`time_wait`

📌 为什么 `TIME_WAIT` 状态需要等待 2 倍 MSL？

✅ 关键概念：

- **MSL（Maximum Segment Lifetime）**：最大报文生存时间，通常为 **30 秒到 1 分钟**。
- **TIME_WAIT 等待 2 倍 MSL 的原因**：
    1. **确保最后一个 ACK 能被对方收到**：如果对方没有收到 ACK，会重发 FIN，**TIME_WAIT** 状态可以接收并再次发送 ACK。
	    1. 简单来说就是避免ACK包还没有被被关闭方收到，就直接关闭连接了
    2. **防止旧连接的数据干扰新连接**：等待 2MSL 确保**旧连接中的所有报文都从网络中消失**，避免影响后续使用相同端口的新连接。

✅ 总结：

TIME_WAIT 是 TCP 协议中为了**可靠关闭连接**而设计的机制，确保连接的**双向关闭过程完整**，并避免潜在的报文干扰。

![[Pasted image 20250704142051.png]]


---

📌 为什么**会出现大量 `CLOSE_WAIT` 状态**？

✅ 1. `CLOSE_WAIT` 是什么？

- 表示 **本端（被动关闭方）收到了对方的 FIN 包**，但还没有调用 `close()` 释放连接资源。

✅ 2. 常见原因：

- **被动关闭方未及时释放端口资源**：
    - 程序没有及时调用 `close()`，导致连接一直处于 `CLOSE_WAIT` 状态。
- **并发请求太多**：
    - 系统处理不过来，导致大量连接堆积在 `CLOSE_WAIT`。
- **资源泄露或代码逻辑问题**：
    - 比如 socket 没有正确关闭，或者线程阻塞未能执行关闭逻辑。
	    - 所以需要使用`defer conn.Close()`来关闭连接
	    - 否则，服务端持续在`close_wait`状态，客户端持续在`finish_wait`

✅ 3. 解决建议：

- 检查代码中是否在接收到 FIN 后及时调用了 `close()`。
- 优化并发处理逻辑，避免连接堆积。
- 使用工具如 `lsof` 或 `netstat` 定位未关闭的 socket。

---



### 4.TCP流量控制

Tcp需要流量控制，Udp不需要流量控制。因为不可靠的Udp只需要绑定ip和端口就行了，不需要握手，所以不需要***流量控制***和***拥塞控制***

为什么Tcp需要流量控制：
> 由于通讯双方网速不同，通讯方**任一方发送过快**都会导致双方的消息处理不过来，所以需要把**数据放到缓冲区**里。
> 而此时，如果缓冲区满了，发送方还在疯狂发送，那么接收方就只能把数据包丢弃。因此我们需要控制发送速率

我们的缓冲区剩余大小称之为“**接收窗口**”，用变量win表示；如果win=0，则发送方停止发送



![[Pasted image 20250704144905.png|888]]

- 接收方缓冲区为 4K。
- 发送方每次根据窗口大小发送数据。
- 当窗口为 0 时，发送方暂停发送，等待窗口恢复。

### 5. TCP拥塞控制


流量控制和拥塞控制是两个概念，拥塞控制是为了调节**网络的负载**。
当接收方网络资源繁忙的时候，因为 未能及时发送ACK包给发送方，导致发送方重传大量数据，这样会导致网络更加的拥堵。
因此拥塞控制就是：**动态调整win的大小**，不只是以来缓冲区大小来确定窗口大小


**(1) 慢开始(慢启动)和拥塞避免**

**慢开始**：在**数个cwnd(拥塞窗口)的周期**里，**逐步提升**发送的数据包的数量；慢慢地探测到网络承受能力的上限
 **Congestion Window（拥塞窗口）**：`cwnd` 是发送方维护的一个变量，用来控制**最多可以发送多少数据而不被确认**

![[Pasted image 20250704145453.png|888]]

✅ 每轮传输与确认过程：

1. **轮次 1**（cwnd = 1）：
    - 发送：M1
    - 确认：确认 M1
2. **轮次 2**（cwnd = 2）：
    - 发送：M2、M3
    - 确认：确认 M2-M3
3. **轮次 3**（cwnd = 4）：
    - 发送：M4 到 M8
    - 确认：确认 M4-M8

✅ 总结：

- 每轮确认后，拥塞窗口（cwnd）**指数增长**。
- 这是 TCP 拥塞控制中的 **慢启动阶段**，用于快速探测网络带宽能力。


![[Pasted image 20250704145927.png|666]]


📌 TCP 拥塞控制中的 cwnd（拥塞窗口）变化过程

✅ 1. **慢启动（Slow Start）阶段**

- 拥塞窗口（cwnd）**指数增长**。
- 每收到一个 ACK，cwnd 翻倍，快速探测网络带宽。

✅ 2. **拥塞避免（Congestion Avoidance）阶段**

- cwnd 增长变为**线性增加**（加法增大），每轮增加一个 MSS（最大报文段）。

✅ 3. **网络拥塞发生**

- 当检测到丢包或超时（**这里和下面的条件类似，例如收到3个重复的ACK包**），认为网络拥塞。

✅ 4. **乘法减小（Multiplicative Decrease）**

- cwnd 被**乘法减小**（通常减半），进入恢复阶段。


🧠 **总结**：

TCP 通过“**加法增大，乘法减小**”的策略，在效率与稳定之间取得平衡，动态调整发送速率以适应网络状况。

但是这又引出了这样的“算法”的问题：当出现网络拥塞情况的时候，直接将cwnd降为1 ，这**大大影响了网络传输的效率**（和稳定性），因此引出了下面的新的算法 -> **快重传和快恢复**



---


(2) **快速重传和快速恢复**

快速重传和快速恢复避免了慢启动的问题

![[Pasted image 20250704151035.png|666]]

**概括流程**：
+ 预设的初始ssthresh，例如16
+ 首先进入慢启动流程，指数增长cwnd（提高发送包的数量）
+ 达到ssthresh，转为加法增大
+ 收到**3个重复的ACK包**，判定出现了丢包或者延时
	+ 为什么是3个重复的ACK包而不是2个或者4个？首先，这是写在TCP算法里的一个**高置信度的丢包信号**(概率模型)
		+ - **如果只等 2 个重复 ACK** 就重传，可能是“虚惊一场”：
		    - 网络可能只是乱序传输，包并没有真正丢失。
		    - 这样会导致**不必要的重传**，浪费带宽。
		- **如果等 4 个或更多重复 ACK**，虽然更稳妥，但：
			- 会导致**重传延迟增加**，影响性能。
			- 丢包恢复不够及时，影响吞吐量
- 执行快重传：快速检测并修复丢包（重新发送数据包），而不必等到超时
- 执行快恢复：
	- 将 `ssthresh` 设置为当前 `cwnd` 的一半（乘法减小）。
	+ 将 `cwnd` 设置为 `ssthresh + 3`（因为已经收到 3 个重复 ACK）。
	+ 进入 **拥塞避免阶段**，开始线性增长。

---

### 6. 粘包/拆包


发送的过程由linux内核处理，tcp会根据缓冲区大小来决定是否需要粘包；如果一次请求的数据过多，则会拆成两部分进行发送；这是在传输层处理的

而我们只需要在应用层进行处理，避免粘包和拆包对我们的程序逻辑产生影响

**出现粘包和拆包的原因：**

🔹 1. 应用程序写入数据 **大于套接字缓冲区大小**

- **现象**：拆包
- **原因**：数据太大，TCP 无法一次性发送，必须分段传输。
- **结果**：接收方需要拼接多个 TCP 报文段才能还原完整消息。

---

🔹 2. 应用程序多次写入数据，每次写入 **小于缓冲区大小**

- **现象**：粘包
- **原因**：TCP 为了提高效率，会将多次写入的数据合并后一起发送。
- **结果**：接收方一次性收到多个消息，需要拆分。

---

🔹 3. TCP 分段时超过 **MSS（最大报文段长度）**

- **现象**：拆包
- **原因**：如果  **TCP** **报文长度 - 头部长度 > MSS**，TCP 会自动分段。
- **结果**：接收方需要重组这些分段。
---
🔹 4. 接收方不及时读取socket中的缓冲区数据
- **现象**：粘包





**我们如何在应用层来处理粘包和拆包？**


📦 如何获取完整的应用数据报文？

由于 TCP 是面向字节流的协议，不保留消息边界，因此在接收端需要自行处理“粘包”和“拆包”问题。

1️⃣ 使用带消息头的协议（Length + Body）

- **做法**：在每条消息前加上一个固定长度的“消息头”，用于表示消息体的长度。
- **优点**：通用性强，适用于二进制协议。
- **示例**：

```text
  [4字节长度][消息体]
```

---

2️⃣ 设置定长消息

- **做法**：每条消息长度固定，不足部分用特定字符（如空格、0）填充。
- **优点**：实现简单。
- **缺点**：浪费空间，不适合变长数据。

---

3️⃣ 设置消息边界符

- **做法**：使用特定字符（如 `\n`）作为消息结束标志。
- **优点**：适合文本协议，如 **Redis**、**HTTP**。
- **缺点**：消息体中不能包含边界符，或需转义处理。

---

4️⃣ 使用复杂协议（如 JSON、Protobuf）

- **做法**：使用结构化协议格式，结合长度字段或边界符。
- **优点**：支持嵌套结构、类型定义，适合复杂业务场景。
- **缺点**：需要额外解析库。

---


举例，使用自定义的消息头，实现解决粘包问题：

```go
const Msg_Header = "12345678" //自定义消息头
// 实现消息的编码（二进制）
func Encode(bytesBuffer io.Writer, content string) error {
	//msg_header + content_len + content : 避免粘包情况
	// 8+4+content_len(文本长度)
	//二进制，写入缓冲区:使用大端序
	if err := binary.Write(bytesBuffer, binary.BigEndian, []byte(Msg_Header)); err != nil {
		return err
	}
	clen := int32(len([]byte(content))) //将content写入
	if err := binary.Write(bytesBuffer, binary.BigEndian, clen); err != nil {
		return err
	}
	if err := binary.Write(bytesBuffer, binary.BigEndian, []byte(content)); err != nil {
		return err
	}
	return nil
}

// 解码过程
func Decode(bytesBuffer io.Reader) (bodyBuf []byte, err error) {
	MagicBuf := make([]byte, len(Msg_Header))
	if _, err := io.ReadFull(bytesBuffer, MagicBuf); err != nil {
		return nil, err
	}
	if string(MagicBuf) != Msg_Header { //判断消息头是否正确
		return nil, errors.New("msg_header error")
	}
	lengthBuf := make([]byte, 4) //读取content的长度
	if _, err = io.ReadFull(bytesBuffer, lengthBuf); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(lengthBuf) //大端序转换为数字
	bodyBuf = make([]byte, length)
	//读取实际的数据
	if _, err = io.ReadFull(bytesBuffer, bodyBuf); err != nil {
		return nil, err
	}
	return bodyBuf, nil

}
```








### 7. `TCP`总结

![[Pasted image 20250707153702.png|300]]

(1) `server`

```go
func process(conn net.Conn) {
	defer conn.Close()
	for {
		bt, err := unpack.Decode(conn)
		if err != nil {
			log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
			log.Fatal(err)
			break
		}
		str := string(bt)
		fmt.Printf("receive from connect failed, err :=%v\n", str)

	}
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9090") //step 1
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := listener.Accept() //step 2 创建socket
		if err != nil {
			log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
			log.Fatal(err)
		}
		go process(conn) //step3
	}
}

```

---

(2) `client`

```go

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9090")
	if err != nil {
		log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
		log.Fatal(err)                               //输出日志信息后，立即终止程序（调用 os.Exit(1)）。
	}
	//net.Conn接口转换为io.Writer接口
	unpack.Encode(conn, "hello world 0 !!!") //组建完整的消息并发送

}
```

---


### 8. UDP总结








---


### 9.如果不执行close ，会发生什么？



```go

func process(conn net.Conn) {
	defer conn.Close() //不执行Close
	for {
		bt, err := unpack.Decode(conn)
		...
	}
}
```



```bash
netstat -Aaln | grep 9090 #查询端口占用
```


还是从图上找答案，得分别从客户端和服务端两个角度来回答：
+ **客户端**：将**持续保留这个socket连接**，并且这个连接进入无法释放的状态（这就是socket泄漏），也不会进入`close_wait`状态
+ **服务端**：收到了客户端的close请求，并且返回ack包；但是如果此时服务端不执行`conn.Close()`函数，则**会进入`close_wait`状态**


---


### 10.Http Server与Client

![[Pasted image 20250707155349.png|300]]

关键：理解**函数是一等公民**

> 将函数作为一种数据类型， 可以实现回调函数（闭包）


---

**(1) HTTP Server**

这里着重需要考虑的其实不是main函数（我们自己写的代码），而是http标准库中，如何一步步调用，实现监听服务的过程

```go

func main() {
	// 创建路由器
	mux := http.NewServeMux()
	// 设置路由规则
	mux.HandleFunc("/bye", sayBye)
	// 创建服务器
	server := &http.Server{
		Addr:         Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,//这个写法比较怪
	}
	// 监听端口并提供服务
	log.Println("Starting httpserver at "+Addr)
	log.Fatal(server.ListenAndServe())
}

func sayBye(w http.ResponseWriter, r *http.Request) {
	time.Sleep(1 * time.Second)
	w.Write([]byte("bye bye ,this is httpServer"))
}

```





📌 核心结构：`ServeMux`

```go
type ServeMux struct {
    mu sync.RWMutex
    m  map[string]muxEntry
}
```

- `mu`：读写锁，用于并发安全地访问路由表。
- `m`：路由映射表，键是 URL 路径（如 `/hello`），值是 `muxEntry`（包含处理器等信息）。

---

🧩 路由注册流程

1. 使用 `HandleFunc` 或 `Handle` 注册路由

```go
http.ServeMux.HandleFunc(pattern, handlerFunc)
```

或

```go
http.ServeMux.Handle(pattern, handler)
```

2. 实际操作

```go
mux.m[pattern] = e
```

- 将路由路径 `pattern` 和对应的处理器 `e`（即 `muxEntry`）存入 `m` 映射表中。



---

**(2) HTTP Client**



📌 核心结构与概念

1. **`Client` 结构体**

```go
type Client struct {
    Transport RoundTripper
    Timeout   time.Duration
}
```

- `Transport`：实现了 `RoundTripper` 接口，用于实际发送 HTTP 请求。
- `Timeout`：设置请求的超时时间。

---

2. **`RoundTripper` 接口**

```go
type RoundTripper interface {
    RoundTrip(*Request) (*Response, error)
}
```

- 定义了发送 HTTP 请求的核心方法 `RoundTrip`。
- 所有自定义传输逻辑都需实现该接口。

---

3. **请求流程调用链**

```go
func (c *Client) Get(url string) //自定义的client调用
    ↓ //后面的client.go都是标准库
c.Do(req) //client.go:484
    ↓
c.do(req) //client.go:587
    ↓
c.send(req, deadline) //client.go:728
    ↓
send(req, c.transport(), deadline)//client.go:128
	↓
resp,err=rt.RoundTrip(req) //client.go:259;基于RoundTripper接口实现的函数
	RoundTrip(*Request) (*Response, error)
	↓
pconn, err := t.getConn(treq, cm) //transport.go:685;获取pconn连接
	↓
resp, err = pconn.roundTrip(treq) //transport.go:696;调用pconn的roundtrip

```

- `Get()` 是对外暴露的简便方法。
- 内部依次调用 `Do → do → send`，最终通过 `Transport.RoundTrip()` 发起请求。

---

4. **响应处理**

```go
resp, err = req
```

- 最终返回 `Response` 和 `error`，供调用方处理。

---

✅ 总结

|项目|说明|
|---|---|
|`Client`|封装 HTTP 请求的客户端结构|
|`Transport`|实际发送请求的接口实现|
|`Timeout`|请求超时时间|
|`RoundTrip`|核心请求方法|
|调用链|`Get → Do → do → send → RoundTrip`|


---

**(3) HTTP Transport**


```go
type Transport struct {
	idleMu       sync.Mutex
	closeIdle    bool                                // user has requested to close all idle conns
	idleConn     map[connectMethodKey][]*persistConn // most recently used at end
	idleConnWait map[connectMethodKey]wantConnQueue  // waiting getConns
	...
	}
```

对于前面提到的客户端，下一步是关键的roundtrip配置



---


### 11. `RoundTrip`


![[Pasted image 20250708134533.png|666]]

![[Pasted image 20250708134712.png|666]]

![[Pasted image 20250708134800.png|666]]

连接建立的超时时间是前半段，后半段是请求完毕后能保持多长时间



---

## 第三章 功能设计

### 1.功能预览与介绍

采用标准的企业级开发流程，来理解如何进行开发




+ 开发前的准备
	+ 功能预览
	+ 功能点拆分
	+ 功能实现思考
	+ 前后端开发如何不阻塞？
+ 后台管理功能
	+ 每个租户有一个token，实现鉴权：拿到appid
+ 实现多服务代理功能与租户接入功能
	+ TCP
	+ HTTP
	+ gRPC：和HTTP区别主要在于metadata
+ 大盘
	+ 通过中间件的统计，拿到数据并显示到线上

![[Pasted image 20250708141858.png|666]]

![[Pasted image 20250708142113.png|666]]

🔹HTTP 服务信息（7层）

- 多策略负载均衡
- WebSocket 支持
- 请求超时控制
- 限流
- 白名单限制
- 前置匹配
- HTTPS 支持
- `strip_uri`（去除 URI 前缀）
- URL 重写
- Header 头转换

🔹 TCP 服务信息（4层）

- 多策略负载均衡
- 限流
- 白名单限制

🔹 gRPC 服务信息（7层）

- 多策略负载均衡
- 限流
- 白名单限制
- Metadata 转换

🔹 基于 JWT 的多租户接入功能

- 支持 HTTP 和 gRPC 接入代理


---

### 2.前后端开发如何才能不阻塞？

总结起来是一个扯皮的问题，怎么避免前端后端互相依赖的问题

解决方法：
+ 前端直接代理后端的mock接口做开发测试
+ 确认返回格式后，由前端独立mock数据
+ 后端接口开发完毕，替换相应的mock接口->提供一个`swagger`接口文档，直接模拟ajax发送请求

---


## 第四章 网络代理


### 1.网络代理的基础知识

![[Pasted image 20250708150824.png|666]]

(1) 什么是网络代理？

1. 用户发起请求
	用户通过代理服务器发送请求。
2. 请求转发
	请求通过网络代理被转发到目标服务器。
3. 响应返回
	目标服务器处理请求后，将响应通过代理服务器回传给用户。

---
网络代理和网络转发的区别

网络转发：

![[Pasted image 20250708152626.png|666]]


网络代理：
![[Pasted image 20250708152648.png|666]]
代理服务器接受客户端的接受处理，发送给实际服务器。
客户端不知道不知道实际服务器的存在，

---

网络代理（Proxy）

- 用户**不直接连接目标服务器**。 
- 由**代理服务器代替用户发起连接**，获取数据后再返回给用户。
- 常用于：
    - 隐藏用户真实 IP
    - 实现访问控制
    - 加速缓存
    - 跨网络访问资源

---
网络转发（Forwarding）

- 是**路由器对数据报文的转发操作**。
- 在转发过程中，可能会对数据包进行修改（如 NAT、TTL 减一等）。
- 属于网络层（第 3 层）操作，强调的是**数据包的路径选择与转发效率**。


---

(2) 正向代理和反向代理的区别:
🔹 正向代理（Forward Proxy）

- **定义**：一种**客户端代理技术**，代理客户端向目标服务器发起请求。
- **作用**：
    - 帮助客户端访问原本无法访问的服务资源（如被屏蔽的网站）
    - 隐藏客户端真实 IP
- **常见示例**：
    - 浏览器 Web 代理
    - VPN

🔹 反向代理（Reverse Proxy）

- **定义**：一种**服务端代理技术**，代理服务器接收客户端请求并转发给后端服务器。
- **作用**：
    - 实现负载均衡
    - 缓存加速
    - 提供安全校验
    - 隐藏服务器真实 IP
- **常见示例**：
    - LVS 技术
    - Nginx 的 `proxy_pass` 配置

---


### 2.用最简单的方式实现正向代理

实现正向代理，主要是一个代理服务器，接收到client的请求，就client请求转发到目标服务器，再将response写回客户端
简单来说，就是实现ServeHTTP接口

+ 当以transport连接池
+ 浅拷贝对象：避免修改操作影响原生http.Request
+ 通过Header头的`X-Forwarded-For`字段，获取客户端ip
	+ `net.SplitHostPort`获取客户端ip
	+ `outReq.Header\["..."]`
	+ `strings.Join`
	+ `outReq.Header.Set("X-forwarded-For",clientIP)`
+ 请求下游：
	+ `transport.roundtrip(outreq)`：向实际服务器发送request，拿到res
	+ `rw.Header().Add(key,v)` //向客户端的rw，添加header的键值对，等待写入
	+ `rw.WriteHeader(res.StatusCode)` //添加状态码
	+ `io.Copy(rw,res.Body)`//写入res的body
	+ 关闭连接

```go
type Pxy struct {
}

func (p *Pxy) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	tsp := http.DefaultTransport
	outReq := new(http.Request)
	*outReq = *req //浅拷贝
	if clientIP, _, err := net.SplitHostPort(req.RemoteAddr); err != nil {
		//忽略的第二个参数是port，因为我们并不关心client的req是从哪个port发送的
		if prior, ok := outReq.Header["X-forwarded-For"]; ok {
			//将prior由字符串切片，转换为以", "为分割的字符串
			clientIP = strings.Join(prior, ", ") + ", " + clientIP //加上一个逗号
		}
		outReq.Header.Set("X-forwarded-For", clientIP)
		fmt.Println("clientIP:", clientIP)
	} else {
		log.Fatal("获取客户端ip失败")
	}

	//2.请求下游
	res, err := tsp.RoundTrip(outReq)
	if err != nil {
		log.Fatal("获取下游响应失败")
	}
	//写回客户端
	for k, v := range res.Header {
		//处理一对多的关系
		for _, val := range v {
			rw.Header().Add(k, val)
		}
	}
	//添加状态码
	rw.WriteHeader(res.StatusCode)
	io.Copy(rw, res.Body)
	res.Body.Close() //关闭下游连接
}

func main() {
	fmt.Println("serve on:8089")
	http.Handle("/", &Pxy{})
	log.Fatal(http.ListenAndServe("0.0.0.0:8089", nil))
}

```



---


### 3.反向代理


![[Pasted image 20250708165013.png|666]]

用户根本不知道反向代理后面有多少台服务器，用户只和反向代理服务器操作
反向代理的工作：
+ 请求转发
+ 安全校验
+ 负载均衡
+ 等等

---

(1) 实现一个简单的**反向代理**

首先需要实现“被反向代理”的`realserver`

这里使用了http的默认路由表设计


```go

// 实现 RealServer
type RealServer struct {
	Addr string
}

func (r *RealServer) Run() {
	log.Println("Starting http server at+", r.Addr)
	mux := http.NewServeMux() //http的路由器
	mux.HandleFunc("/", r.HelloHandler)
	mux.HandleFunc("/base/error", r.ErrorHandler)
	server := &http.Server{
		Addr:         r.Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,
	}
	go func() { //启动协程，后台监听
		log.Fatal(server.ListenAndServe())
	}()

}
func (r *RealServer) HelloHandler(rw http.ResponseWriter, req *http.Request) {
	upath := fmt.Sprintf("http://%s%s\n", r.Addr, req.URL.Path)
	io.WriteString(rw, upath)
}
func (r *RealServer) ErrorHandler(rw http.ResponseWriter, req *http.Request) {
	upath := "error handler"
	rw.WriteHeader(http.StatusNotFound)
	io.WriteString(rw, upath)
}
```

接下来是实现反向代理，也就是类似于正向代理，接受客户端的请求，并转发到`realserver`

```go
var (
	proxy_addr = "http://127.0.0.1:2003" //代理地址
	port       = "2002"                  //服务端口
)

func handler(rw http.ResponseWriter, req *http.Request) {
	//解析代理地址
	proxy, err := url.Parse(proxy_addr) //解析代理的地址
	req.URL.Scheme = proxy.Scheme
	req.URL.Host = proxy.Host //修改req到目标地址
	transport := http.DefaultTransport
	resp, err := transport.RoundTrip(req) //关键：Roundtrip
	if err != nil {
		log.Println("error")
		return
	}
	//把下游请求返回给上游
	for k, v := range resp.Header {
		for _, value := range v {
			rw.Header().Add(k, value)
		}
	}
	//写入Body
	// 	io.Copy(rw, resp.Body) //标准写法
	bufio.NewReader(resp.Body).WriteTo(rw) //带缓冲区的写法：更加适用于小片频繁数据的写法
	resp.Body.Close()                      //关闭连接
}
func main() {
	http.HandleFunc("/", handler) //处理代理请求
	log.Println("Start serving on port " + port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
```

```bash
curl 'http://127.0.0.1:2002/sdadas?aaa=1'
```

---
### 4.简单的代理的不足之处

+ 错误回调和错误日志处理
+ 更改代理返回内容
+ 负载均衡
+ url重写（将地址前缀转换为其他前缀)
+ 限流、熔断、降级
+ 数据统计
+ 权限认证

基于官方的`ReverseProxy`来扩展功能,官方文档 [链接]([Package httputil - The Go Programming Language](https://golang.google.cn/pkg/net/http/httputil/))
+ 4种**负载轮询**类型实现以及**接口封装**
+ 扩展**中间件**支持：限流、熔断实现、权限、数据统计
功能点：
+ 更改内容支持
+ 错误信息回调
+ 支持自定义负载均衡策略
+ url重写功能
+ 连接池的功能
+ 支持websocket服务
+ 支持https代理

---

### 5.基于`httputil`标准库的ReverseProxy实现反向代理

```go
var addr = "127.0.0.1:2002"

func main() {
	rs1 := "http://127.0.0.1:2003/base" //实现将addr的请求转发到rs1下面;需要先启动对应的realserver
	url1, err1 := url.Parse(rs1)
	if err1 != nil {
		log.Fatal(err1)
	}
	proxy := httputil.NewSingleHostReverseProxy(url1)
	log.Println("Starting http server at " + addr)
	//addr,handler(由于proxy实现了httpServe的接口，所以可以作为handler)
	log.Fatal(http.ListenAndServe(addr, proxy))
}

```

步骤如下：
+ 先启动realserver
+ 启动ReverseProxy
+ 使用curl进行测试

```bash
cyan@cyan-debian-server:~/Go_Projects/Go_microservice_web_gateway$ curl 'http://127.0.0.1:2002/sdadas?aaa=1'
http://127.0.0.1:2003/base/sdadas
```

---

### 6. 特殊Header头的知识

在**反向代理**中，有些特殊的Header头需要了解并记住
+ "X-Forwarded-For"：记录最后直连实际服务器之前，整个代理过程的ip，即列表形式的ip
+ "X-Real-IP"：实际请求的IP标记
+ "Connection"：请求的连接状态，是关闭还是连接、还是长连接
+ "TE","Trailer"：请求的传输类型 ； 允许消息方添加的一些元信息

还有第一代理除去标准的逐段传输头：hop-by-hop


(1) X-Forwarded-For

![[Pasted image 20250709165728.png|666]]
这个header是有可能被伪造的；容易被伪造的是在到达实际服务器之后的内容

(2) X-Real-IP

![[Pasted image 20250709165900.png|666]]

+ 请求实际服务器的IP
+ 每过一层代理都会被覆盖掉，只需第一代理设置转发
+ 不会被伪造

简单来说，X-Forwarded-For是有header的配置拿到的，但是X-Real-IP是由库函数根据实际的clientIP来设置的，所以不会被篡改


```bash
curl -H 'X-Forwarded-For:2.2.2.2' '127.0.0.1:2001/test' #这将会篡改X-Forwarded-For
curl -H 'X-Real-IP:2.2.2.2' '127.0.0.1:2001/test' #这将无法篡改X-Real-IP，仍然保持原来的IP
```

---

### 7. `Reverse Proxy`源码分析



(1) 为什么一个Proxy对象可以传入`http.ListenAndServe`函数去执行？

`    proxy := NewSingleHostReverseProxy(url1) //更改为自定义的ReverseProxy函数`


    log.Fatal(http.ListenAndServe(addr, proxy))
因为ListenAndServe接受的是一个`http.Handler`的接口

那么只要实现了Handler接口，就都可以传入`ListenAndServe`函数->如何实现Handler接口？

只要实现了`ServeHttp`函数
```go
ServeHttp(ResponseWriter,*Request) //以函数的形式实现这个接口
```
那么就实现了`Handler接口`，可以执行`ListenAndServe`函数

---



(2) 了解ReverseProxy结构体


```go
type ReverseProxy struct {

	Rewrite func(*ProxyRequest)//新特性
	Director func(*http.Request) //控制器必须是一个函数，函数内部可以对request进行修改

	Transport http.RoundTripper //连接池：用于复用连接
	FlushInterval time.Duration //刷新到客户端的最小间隔

	ErrorLog *log.Logger

	BufferPool BufferPool

	ModifyResponse func(*http.Response) error //如果要修改返回内容，那么需要调用这个方法
	
	//错误处理回调函数
	ErrorHandler func(http.ResponseWriter, *http.Request, error)
}
```
---

（3）重点理解`ServeHTTP`函数的实现

```go

func (p *ReverseProxy) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	transport := p.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	// step 1 :验证请求是否已经终止？

	ctx := req.Context()
	if ctx.Done() != nil {

	} else if cn, ok := rw.(http.CloseNotifier); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()
		notifyChan := cn.CloseNotify()
		go func() {
			select { //监听是否由请求结束的消息通知
			case <-notifyChan:
				cancel()	//比如网络断开或者浏览器关闭，都会触发
			case <-ctx.Done():
			}
		}()
	}
	// step 2 设置请求的ctx信息，用于对下游发起请求
	outreq := req.Clone(ctx) //这里直接把body和request一起拷贝了
	//做一些对上游的数据的处理
	if req.ContentLength == 0 {
		outreq.Body = nil // Issue 16036: nil Body for http.Transport retries
	}
	if outreq.Body != nil {
		defer outreq.Body.Close()
	}
	if outreq.Header == nil {
		outreq.Header = make(http.Header) // Issue 33142: historical behavior was to always allocate
	}
	
	if (p.Director != nil) == (p.Rewrite != nil) {
		p.getErrorHandler()(rw, req, errors.New("ReverseProxy must have exactly one of Director or Rewrite set"))
		return
	}

	if p.Director != nil {
		p.Director(outreq) //修改Req，进行自定义操作
		if outreq.Form != nil {
			outreq.URL.RawQuery = cleanQueryParams(outreq.URL.RawQuery)
		}
	}
	outreq.Close = false //连接可复用，打一个标记

	reqUpType := upgradeType(outreq.Header) //获取Upgrade头，判断是否存在这个字段
	if !ascii.IsPrint(reqUpType) {
		p.getErrorHandler()(rw, req, fmt.Errorf("client tried to switch to invalid protocol %q", reqUpType))
		return
	}
	removeHopByHopHeaders(outreq.Header) //清除所有的Connection相关的信息

	//删除其他所有的字段，除了"Te"和"trailers"这两个字段
	if httpguts.HeaderValuesContainsToken(req.Header["Te"], "trailers") {
		outreq.Header.Set("Te", "trailers")
	}

	if reqUpType != "" {
		//设置Connetion和Upgrade
		outreq.Header.Set("Connection", "Upgrade")
		outreq.Header.Set("Upgrade", reqUpType)
	}

	if p.Rewrite != nil {
	
		outreq.Header.Del("Forwarded")
		outreq.Header.Del("X-Forwarded-For")
		outreq.Header.Del("X-Forwarded-Host")
		outreq.Header.Del("X-Forwarded-Proto")

		// Remove unparsable query parameters from the outbound request.
		outreq.URL.RawQuery = cleanQueryParams(outreq.URL.RawQuery)

		pr := &ProxyRequest{
			In:  req,
			Out: outreq,
		}
		p.Rewrite(pr)
		outreq = pr.Out
	} else {
		// 6.追加clientIP信息
		if clientIP, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
			// If we aren't the first proxy retain prior
			// X-Forwarded-For information as a comma+space
			// separated list and fold multiple headers into one.
			prior, ok := outreq.Header["X-Forwarded-For"]
			omit := ok && prior == nil // Issue 38079: nil now means don't populate the header
			if len(prior) > 0 {
				clientIP = strings.Join(prior, ", ") + ", " + clientIP
			}
			if !omit {
				outreq.Header.Set("X-Forwarded-For", clientIP)
			}
		}
	}
	
	if _, ok := outreq.Header["User-Agent"]; !ok {
		// If the outbound request doesn't have a User-Agent header set,
		// don't send the default Go HTTP client User-Agent.
		outreq.Header.Set("User-Agent", "")
	}

	var ( //并发安全设置（新特性）
		roundTripMutex sync.Mutex
		roundTripDone  bool
	)
	trace := &httptrace.ClientTrace{
		Got1xxResponse: func(code int, header textproto.MIMEHeader) error {
			roundTripMutex.Lock()
			defer roundTripMutex.Unlock()
			if roundTripDone {
				// If RoundTrip has returned, don't try to further modify
				// the ResponseWriter's header map.
				return nil
			}
			h := rw.Header()
			copyHeader(h, http.Header(header))
			rw.WriteHeader(code)

			// Clear headers, it's not automatically done by ResponseWriter.WriteHeader() for 1xx responses
			clear(h)
			return nil
		},
	}
	outreq = outreq.WithContext(httptrace.WithClientTrace(outreq.Context(), trace))
	// step 7 向下游请求数据
	res, err := transport.RoundTrip(outreq)
	roundTripMutex.Lock()
	roundTripDone = true
	roundTripMutex.Unlock()
	if err != nil {
		p.getErrorHandler()(rw, outreq, err)
		return
	}
	// step8 处理升级协议请求
	// Deal with 101 Switching Protocols responses: (WebSocket, h2c, etc)
	if res.StatusCode == http.StatusSwitchingProtocols { //验证是否完成了协议切换的状态（101状态码）
		if !p.modifyResponse(rw, res, outreq) {
			//可以对101协议的请求，做一下更改的请求处理
			return
		}
		p.handleUpgradeResponse(rw, outreq, res) //升级当前请求为对应的协议（点进去看）
		return
	}
	// 移除逐段头部
	//从下游返回数据，要把下游中返回的没有用的数据删除掉
	removeHopByHopHeaders(res.Header)
	// 执行modify操作：修改返回内容（例如处理status不是OK的情况）
	if !p.modifyResponse(rw, res, outreq) {
		return
	}
	//step11:拷贝头部的数据
	copyHeader(rw.Header(), res.Header)

	// The "Trailer" header isn't included in the Transport's response,
	// at least for *http.Transport. Build it up from Trailer.
	// 处理trailer头部（暂时没用）
	announcedTrailers := len(res.Trailer)
	if announcedTrailers > 0 {
		trailerKeys := make([]string, 0, len(res.Trailer))
		for k := range res.Trailer {
			trailerKeys = append(trailerKeys, k)
		}
		rw.Header().Add("Trailer", strings.Join(trailerKeys, ", "))
	}
	// step12 写入状态码（下游的状态码，返回给上游）
	rw.WriteHeader(res.StatusCode)
	// step13 周期刷新下游的内容到上游response
	err = p.copyResponse(rw, res.Body, p.flushInterval(res))
	if err != nil { //验证拷贝过程是否出错
		defer res.Body.Close()
		// Since we're streaming the response, if we run into an error all we can do
		// is abort the request. Issue 23643: ReverseProxy should use ErrAbortHandler
		// on read error while copying body.
		if !shouldPanicOnCopyError(req) {
			p.logf("suppressing panic for copyResponse error in test; copy error: %v", err)
			return
		}
		panic(http.ErrAbortHandler)
	}
	// 关闭连接
	res.Body.Close() // close now, instead of defer, to populate res.Trailer
	//trailer逻辑处理
	if len(res.Trailer) > 0 {
	// 刷新到上游的数据里
		http.NewResponseController(rw).Flush()
	}

	if len(res.Trailer) == announcedTrailers {
		copyHeader(rw.Header(), res.Trailer)
		return
	}

	for k, vv := range res.Trailer {
		k = http.TrailerPrefix + k
		// 读取trailer的头，设置到上游的header里
		for _, v := range vv {
			rw.Header().Add(k, v)
		}
	}
}
```





```go
// 处理协议升级的函数
func (p *ReverseProxy) handleUpgradeResponse(rw http.ResponseWriter, req *http.Request, res *http.Response) {
	reqUpType := upgradeType(req.Header)
	resUpType := upgradeType(res.Header)
	//检查请求和响应中的 `Upgrade` 协议类型是否一致，且为合法 ASCII 字符。否则调用 `ErrorHandler` 报错。
	if !ascii.IsPrint(resUpType) { // We know reqUpType is ASCII, it's checked by the caller.
		p.getErrorHandler()(rw, req, fmt.Errorf("backend tried to switch to invalid protocol %q", resUpType))
		return
	}
	if !ascii.EqualFold(reqUpType, resUpType) {
		p.getErrorHandler()(rw, req, fmt.Errorf("backend tried to switch protocol %q when %q was requested", resUpType, reqUpType))
		return
	}
	//确保响应体实现了 `io.ReadWriteCloser` 接口，否则报错。
	backConn, ok := res.Body.(io.ReadWriteCloser)
	if !ok {
		p.getErrorHandler()(rw, req, fmt.Errorf("internal error: 101 switching protocols response with non-writable body"))
		return
	}

	rc := http.NewResponseController(rw)
	//使用 `http.NewResponseController(rw).Hijack()` 获取底层连接和缓冲写入器。若不支持 Hijack，则报错。
	conn, brw, hijackErr := rc.Hijack()
	if errors.Is(hijackErr, http.ErrNotSupported) {
		p.getErrorHandler()(rw, req, fmt.Errorf("can't switch protocols using non-Hijacker ResponseWriter type %T", rw))
		return
	}

	backConnCloseCh := make(chan bool)
	//启动 goroutine 监听请求取消或连接关闭，确保及时关闭后端连接，防止资源泄露。
	go func() {
		// Ensure that the cancellation of a request closes the backend.
		// See issue https://golang.org/issue/35559.
		select {
		case <-req.Context().Done():
		case <-backConnCloseCh:
		}
		backConn.Close()
	}()
	defer close(backConnCloseCh)

	if hijackErr != nil {
		p.getErrorHandler()(rw, req, fmt.Errorf("Hijack failed on protocol switch: %v", hijackErr))
		return
	}
	defer conn.Close()
	//将响应头复制到客户端，并清空 `res.Body`，只写入头部。
	copyHeader(rw.Header(), res.Header)

	res.Header = rw.Header()
	res.Body = nil // so res.Write only writes the headers; we have res.Body in backConn above
	if err := res.Write(brw); err != nil {
		p.getErrorHandler()(rw, req, fmt.Errorf("response write: %v", err))
		return
	}
	if err := brw.Flush(); err != nil {
		p.getErrorHandler()(rw, req, fmt.Errorf("response flush: %v", err))
		return
	}
	errc := make(chan error, 1)
	//使用 `switchProtocolCopier` 启动两个 goroutine：一个从客户端复制到后端，一个从后端复制到客户端，直到任一方向出错。
	spc := switchProtocolCopier{user: conn, backend: backConn}
	go spc.copyToBackend(errc)
	go spc.copyFromBackend(errc)
	<-errc
}

```

---


### 8. 扩展`ReverseProxy`的功能

+ 负载均衡
+ 中间件支持
	+ 限流、熔断
	+ 权限认证
	+ 数据统计（单机+分布式）

---


(1) 四大负载均衡策略

+ 随机负载->随机的选择负载
+ 轮询负载->按照固定的顺序，例如ABC，选择负载
+ 加权负载->给目标设置权重，按照权重轮询
+ 一致性hash负载->在geecache里使用过的策略











![[Pasted image 20250710142148.png|666]]
这里的totalWeight实际上是全部节点的权重(effectiveWeight)之和
这样就会以effectiveWeight的权重来保证被轮询的次数





---









## 第五章 后端开发





### 1. 数据库表


数据库三大范式：
+ 列不可再分：服务名、服务描述
+ 属性完全依赖于主键：服务名、服务描述依赖于服务ID
+ 属性直接依赖于主键：`http`,`tcp`,`grpc`规则各自一张表

数据库表整理与创建： E-R图
+ 管理员实体
+ 服务以及多种类型实体
+ 租户实体

![[Pasted image 20250712174347.png|777]]


从链接下载SQL脚本，来建立数据库 [链接]([go_gateway/go_gateway.sql at master · e421083458/go_gateway](https://github.com/e421083458/go_gateway/blob/master/go_gateway.sql))

---
数据库基础配置
- ​**​字符集​**​：统一使用 `utf8mb4` 支持全字符集（包括表情符号）
- ​**​校对规则​**​：`utf8mb4_general_ci`（大小写不敏感）
- ​**​事务模式​**​：`SET AUTOCOMMIT=0` 开启手动事务控制
- ​**​时区设置​**​：`SET time_zone = '+00:00'` 使用 UTC 时间

---

####  核心表结构

1. ​**​管理员表 (`gateway_admin`)​**​
    
    - 字段：登录账号、密码盐值、加密密码、创建/更新时间
    - 特性：逻辑删除标记 (`is_delete`)
2. ​**​租户表 (`gateway_app`)​**​
    
    - 关键字段：租户 ID、密钥、IP 白名单
    - 流量控制：日请求量上限 (QPD)、每秒请求上限 (QPS)
3. ​**​服务信息表 (`gateway_service_info`)​**​
    
    - 核心字段：服务类型 (HTTP/TCP/gRPC)、服务名称、描述
    - 结构设计：通过 `load_type` 区分不同协议服务
4. ​**​权限控制表 (`gateway_service_access_control`)​**​
    
    - 功能配置：开启认证、黑白名单 IP、主机白名单
    - 流量限制：客户端 IP 限流、服务级限流
5. ​**​负载均衡配置表 (`gateway_service_load_balance`)​**​
    
    - 策略配置：轮询方式 (随机/权重/ip_hash)
    - 健康检查：TCP 握手检测机制
    - 服务器组：IP 列表、权重配置、禁用列表

---


协议路由规则表

1. ​**​HTTP 规则表 (`gateway_service_http_rule`)​**​
    
    - 匹配方式：URL 前缀 (`rule_type=0`) 或域名 (`rule_type=1`)
    - 高级功能：HTTPS 支持、WebSocket、URL 重写、Header 转换
2. ​**​gRPC 规则表 (`gateway_service_grpc_rule`)​**​
    
    - 核心配置：服务端口
    - 特殊功能：Header 元数据转换
3. ​**​TCP 规则表 (`gateway_service_tcp_rule`)​**​
    
    - 单一关键字段：服务监听端口

---

 数据初始化样例

```
-- 管理员初始账号
INSERT INTO `gateway_admin` VALUES (1, 'admin', 'admin', '加密密码', NOW(), NOW(), 0);

-- 租户示例
INSERT INTO `gateway_app` VALUES (31, 'app_id_a', '租户A', '密钥', '白名单IP', 100000, 100, NOW(), NOW(), 0);

-- HTTP 服务示例
INSERT INTO `gateway_service_http_rule` VALUES (177, 56, 0, '/test_http_service', 1, 1, 1, '重写规则', 'Header转换规则');
```

---

 关键设计特点

1. ​**​逻辑删除机制​**​：所有表包含 `is_delete` 标记位 (0-启用，1-删除)
2. ​**​时间追踪​**​：统一包含 `create_at` 和 `update_at` 时间戳
3. ​**​服务分离设计​**​：不同协议的服务通过独立规则表实现专有配置
4. ​**​可扩展性​**​：
    - IP 列表字段使用 VARCHAR(2000) 支持多IP配置
    - 权重配置与IP列表通过逗号分隔实现关联


---

优化配置

- ​**​索引策略​**​：所有表主键使用 BIGINT 自增 ID
- ​**​存储引擎​**​：统一采用 InnoDB 支持事务


(1) 索引策略

想象你去图书馆找书：

+ 索引​​就像图书馆的**书目卡片**（帮你快速找到书的位置）
+ ​主键​​就像**每本书的​​唯一编码**​​（ISBN 号），绝对不重复
+ BIGINT​​是一种​​超大的数字类型​​（最大到 9,223,372,036,854,775,807）
+ 自增 ID​​ 表示每次新增记录时，系统自动生成​​递增的数字编号​​
​​
为什么这样做？​​
+ 查找速度提升 100 倍：通过主键找数据就像用书号直接找书
	+ 
+ 避免重复：每行数据都有唯一身份标识
+ 超大容量：用 BIGINT 即使有万亿条数据也不会溢出






---


### 2. 后端技术选型

`gin`框架：`gin_scaffold`企业级脚手架

脚手架集成了：

+ 请求链路日志打印，涵盖mysql/redis/request
+ 支持多语言错误信息提示及自定义错误提示
+ 支持了多配置环境
+ 封装了log / redis / mysql / http.client常用方法
+ 支持swagger文档生成

---


(1) 使用`gin_scaffold`脚手架

```bash
git clone https://github.com/e421083458/gin_scaffold.git
cd gin_scaffold
go mod tidy #安装配置依赖
```

如果下面**出现错误**，可以尝试先将`go.mod`,`go.sum`都删除，然后执行:
```bash
go mod init project 
go mod tidy

```
(这的确不是安全的、合适的行为，但他确实帮我解决了版本依赖的问题，我也不知道原理)


然后去配置`conf/mysql_map.toml`、`conf/redis_map.toml`
其中redis只需要管端口，mysql需要管账号密码(debian workstation的mysql账号为root,mysql_wHBsrY)；
我基于1panel安装的docker的mysql

```bash
user=root
passwd=mysql_wHBsrY
```
然后进行测试（先创建对应的数据库和数据库表，然后使用curl测试联通性）
注意这里的测试数据库是"test",测试的表为"area"，**大小写都不能错**

```sql
CREATE DATABASE IF NOT EXISTS `test`
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_general_ci;
  -- 创建数据库并且使用
USE test;

CREATE TABLE `area` (
 `id` bigint(20) NOT NULL AUTO_INCREMENT,
 `area_name` varchar(255) NOT NULL,
 `city_id` int(11) NOT NULL,
 `user_id` int(11) NOT NULL,
 `update_at` datetime NOT NULL,
 `create_at` datetime NOT NULL,
 `delete_at` datetime NOT NULL,
 PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8 COMMENT='area';
INSERT INTO `area` (`id`, `area_name`, `city_id`, `user_id`, `update_at`, `create_at`, `delete_at`) VALUES (NULL, 'area_name', '1', '2', '2019-06-15 00:00:00', '2019-06-15 00:00:00', '2019-06-15 00:00:00');
```

然后启动main.go

```bash
go run main.go
```

使用curl进行测试

```bash
curl 'http://127.0.0.1:8880/demo/dao?id=1'
```
得到的输出正常如下：
```bash
:~/Go_Projects/Go_microservice_web_gateway$ curl 'http://127.0.0.1:8880/demo/dao?id=1'
{"errno":0,"errmsg":"","data":{"id":0,"area_name":"","city_id":0,"user_id":0,"update_at":"0001-01-01T00:00:00Z","create_at":"0001-01-01T00:00:00Z"},"trace_id":"c0a80367687276244a945c0c834241b0","stack":null}
```

然后查看日志，日志有两种内容，都在logs目录下：

+ `gin_scaffold.inf.log`：infromation日志
	+ redis查询信息，通过traceid和日志串起来
+ `gin_scaffold.wf.log`：错误日志

继续部署，测试**参数绑定**与**多语言验证**：

+ **绑定目标​**​：将查询参数自动映射到服务端代码的变量/对象
+ 多语言：根据请求的语言类型（例如中/英)，来返回不同的信息

```bash
curl 'http://127.0.0.1:8880/demo/bind?name=name&locale=zh'
```
>{"errno":2001,"errmsg":"年龄为必填字段,密码为必填字段","data":"","trace_id":"c0a8036768727fe4a8ca5c0cdd09a5b0",...}

这里的错误输出，使用的是中文的错误提示，这就是实现了多语言验证




```bash
curl 'http://127.0.0.1:8880/demo/bind?name=name&locale=en'
```

> {"errno":2001,"errmsg":"Age is a required field,Passwd is a required field","data":"","trace_id":"c0a803676872804e8f785c0cf09efbb0"...}

返回的错误信息转变为了英文

---

gin_scaffold复用的模块之一：`golang_common`

> 配置 Golang 基础服务（mysql、redis、http.client、log）比较繁琐，如果想 **快速接入** 基础服务可以使用本类库。 没有多余复杂的功能，方便你拓展其他功能。 你可以 import 引入直接使用，也可以拷贝代码到自己项目中使用，也可以用于构建自己的基础类库。


需要注意的是，这里的gin_scaffold脚手架已经包含了golang_common项目，也就是不再需要额外的去下载安装了，我们需要做的只是参考的它文档，使用功能 [链接]([e421083458/golang_common: A Quick start, Lightweight, Golang Public Class Library](https://github.com/e421083458/golang_common))


如何解决下面的mysql驱动错误：
```go
cannot use column (variable of struct type Column) as gorm.ColumnType

```
执行：

```bash
go get -u gorm.io/driver/mysql@latest
go clean -modcache 
go mod tidy
```
---


后台管理功能如图：

![[Pasted image 20250713112013.png]]


开发步骤：

- [ ] 目录介绍
- [ ] 串一下代码流程
- [ ] 删除无用的代码
- [ ] 开发管理员接口
- [ ] 开发服务管理接口
- [ ] 开发租户管理接口
- [ ] 开发大屏接口
- [ ] 开发完整整体输出接口文档

---


### 3. 目录结构与功能

> gin_scaffold/
├── conf/           # 配置
├── controller/     # 业务逻辑
├── dao/            # 数据库操作
├── dto/            # 数据传输模型
├── docs/           # API文档
├── logs/           # 日志文件
├── middleware/     # 中间件
├── public/         # 公共资源（全局变量）
├── router/         # 路由定义
├── go.mod          # 依赖管理
├── go.sum
├── main.go         # 入口文件
└── README.md



MVC 是一种软件设计模式，将应用程序分为三个核心组件：

|组件|职责|后端示例|
|---|---|---|
|​**​Model​**​|数据处理逻辑|数据库操作、业务规则计算|
|​**​View​**​|数据展示（前端）|JSON/XML 响应、HTML 模板渲染|
|​**​Controller​**​|接收输入、协调 Model 和 View|处理 HTTP 请求、调用业务逻辑|


![[Pasted image 20250713122119.png]]

​**​责任链断裂​**​
    - Router 应只负责请求分发
    - Controller 应只处理业务逻辑
    - 混在一起会导致：
        - 路由修改需深入业务代码
        - 单元测试复杂度增加

​**​不符合分层原则​**​

	  理想的调用层级：
	`main.go ├── 初始化 Router │   └── 注册路由 → 指向 Controller 方法 └── Controller     ├── 调用 Model     └── 返回 View`


---



### 4. 路由配置与Controll开发


启动服务后进行，进行测试，调取login的api

```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ curl '127.0.0.1:8880/admin_login/login' -d "username=abc&password=2222"
{"errno":0,"errmsg":"","data":"","trace_id":"c0a803676873536eba803acf23b9a0b0","stack":null} 
```

---

（1）如何添加一个服务(API)？
以添加管理员登录服务(登录接口)为例，我们首先需要在`dto`层定义操作的数据结构体与valid(转换)函数；这个服务还不涉及到Service层

```go
// 结构体描述对应于swagger的数据，结构体描述后的注释，也会自动添加到swagger中
type AdminLoginInput struct {
	UserName string `json:"username" form:"username" comment:"用户名" example:"admin" validate:"required,is_valid_username"` //用户名
	Password string `json:"password" form:"password" comment:"密码" example:"DEADBEEF" validate:"required"`                 //密码
}

```
其中结构体描述对应于swagger的数据，结构体描述后的注释，也会自动添加到swagger中

根据context中的信息，来解析参数，验证合法性，再绑定到结构体上

**前端表单**->**POST请求**->**后端Context**->**解析并绑定到结构体成员**,同时进行验证
其中，绑定并验证调用的是中间件，这部分在脚手架中已经完成。

```go
// 结构体校验
func (param *AdminLoginInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

```
然后，编写Controlled层的内容，处理上下文，调用上面的绑定参数流程；
然后创建一个返回的结构体变量，利用中间件，将其返回

```go
// ListPage godoc
// @Summary 管理员登陆
// @Description 管理员登陆
// @Tags 管理员接口
// @ID /admin_login/login
// @Accept  json
// @Produce  json
// @Param body body dto.AdminLoginInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=dto.AdminLoginOutput} "success"
// @Router /admin_login/login [post]
func (adminLogin *AdminLoginController) AdminLogin(c *gin.Context) {
	params := &dto.AdminLoginInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 1001, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	out := &dto.AdminLoginOutput{
		Token: params.UserName,
	}
	middleware.ResponseSuccess(c, out) //返回的out是一个结构体（目前还没完成token的开发)
}
```

在这个过程中，swagger的使用涉及到两点：
+ 在Controlled层，API函数上方，需要有根据模板写好的swag注解
+ 在struct绑定中，需要有对应的结构体描述，用于swag解析
+ 在执行`main.go`前，先执行`swag init`来重新创建swag文档



---

(2) session

注意的是：**Session 本身不需要加密，是因为它不会直接暴露给客户端。**

AdminSessionInfo
+ ID
+ UserName
+ LoginTime

Session 是​**​服务器端存储的用户状态信息​**​，用于在多次 HTTP 请求间保持用户登录状态和数据。工作原理如下：

1. ​**​创建流程​**​：
    
    - 用户登录 → 服务器创建 Session ID（唯一标识符）
    - 服务器存储 Session 数据（如用户ID、权限等）
    - 通过 Set-Cookie 将 Session ID 返回浏览器
2. 使用流程
	- 浏览器自动携带 **Cookie**（含 Session ID）
	- 服务器通过 **Session ID** 查找对应数据，SessionID通常是加密的随机字符串
	- 维持用户登录状态（无需重复认证）



```go
// 保存session
	sessInfo := &dto.AdminSessionInfo{
		ID:        admin.Id,
		UserName:  admin.UserName,
		LoginTime: time.Now(),
	}
	//序列化，转换为byte数组（从结构体转换为json串)
	sessBts, err := json.Marshal(sessInfo)
	if err != nil {
		//一定要进行验证，有些数据无法序列化
		middleware.ResponseError(c, 2002, err)
		return
	}
	sess := sessions.Default(c)
	//2025/07/13 20:18:26 {"id":1,"username":"admin","login_time":"2025-07-13T20:18:26.674118965+08:00"}
	// log.Println(string(sessBts))
	sess.Set(public.AdminSessionInfoKey, string(sessBts))
	sess.Save() //保存到redis
```



---




### 5. Admin的增删改查

关于Admin的api，主要分为两个部分：
+ `admin_login`：管理员登录与登出
+ `admin`：管理员信息获取，管理员密码修改

在这四个API中，以管理员密码修改的API为例，记录一下开发的方法

首先是新建一个路由器，设置好需要启用的中间件，注意的是启用了`SessionAuthMiddleware`中间件进行鉴权
因为我们的逻辑是想要获取管理员信息或者更改密码，都必须是已经登录的状态，也就是**存储了session**

```go
adminRouter := router.Group("/admin")
	adminRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.SessionAuthMiddleware(), middleware.TranslationMiddleware()) 
```

然后调用`Controller层`的路由注册函数

```go
controller.AdminRegister(adminRouter)           //admin : 需要鉴权（必须是已经登录的用户才能操作）
```

在`Controller`层中，添加路由的方法与对应的handler函数

```go
type AdminController struct {
}

func AdminRegister(group *gin.RouterGroup) {
	admin := &AdminController{}
	group.GET("/admin_info", admin.AdminInfo)
	group.POST("/change_pwd", admin.Change_pwd)
}
```

对应的处理函数，主要有三个部分：
+ swag的接口文档注解：在函数体的上方配置swagger中需要的字段
	+ 特别注意的是`@Param`，这里是GET与POST方法的关键区别，决定了是否需要body，以及body被解析成`dto`层的什么结构体
	+ 还有`@Success`，决定了返回的数据类型，例如这里使用的是string，传输一个空字符串代表请求处理成功
+ 参数绑定与合法性验证
	+ 在`dto`层中，调用public的函数，来处理参数绑定的：也就是将context中的参数，绑定的结构体的成员上（这是脚手架自带的功能）
+ 查询数据库
	+ 先读取`session`，反序列化(由字符串转为结构体)，获取session.ID，保存到adminInfo
	+ 根据adminInfo的数据，包含缺省值，通过Find方法，去数据库里查询完整的数据
+ 计算加盐密码
	+ 根据默认的加密策略，从adminInfo的盐值和新输入的password生成新的密码
+ 写入数据库
	+ 调用`Save`方法，将数据写入数据库：在`Save`方法中，调用的是`gorm`的`Save`方法，根据主键自动决定是重新创建数据还是更新数据；同时`gorm`还会自动的去更新admin的`CreateAt`字段和`UpadteAt`字段


```go

// ListPage godoc
// @Summary 修改管理员密码
// @Description 修改管理员密码
// @Tags 管理员接口
// @ID /admin/change_pwd
// @Accept  json
// @Produce  json
// @Param body body dto.AdminLoginInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /admin/change_pwd [post]
func (adminLogin *AdminController) Change_pwd(c *gin.Context) {
	params := &dto.ChangePwdInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 1001, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}

	//	1.读取SessionKey对应json转换为结构体，获取用户信息
	//	2.利用ID或者username去数据库查询
	//	3.利用加盐操作,params.password+ adminInfo.salt通过sha256生成一个新的saltpassword
	//	4.saltPassword==>adminInfo.password，数据库执行保存
	sess := sessions.Default(c)

	sessInfo := sess.Get(public.AdminSessionInfoKey)
	// sessInfo_Str := sessInfo.(string) //类型断言
	adminSessionInfo := &dto.AdminSessionInfo{}
	//将session的数据绑定到结构体
	err := json.Unmarshal([]byte(fmt.Sprint(sessInfo)), adminSessionInfo) //第二个参数为dst
	if err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 首先，先拿到gorm的连接池(从连接池中获取一个连接，复用)
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 查找 user信息
	adminInfo := &dao.Admin{}
	adminInfo, err = adminInfo.Find(c, tx, (&dao.Admin{
		UserName: adminSessionInfo.UserName,
	}))
	if err != nil {
		middleware.ResponseError(c, 2002, err)
	}
	// 生成新的加盐password
	saltPassword := public.GenSaltPassword(adminInfo.Salt, params.Password)

	// 写入数据库
	adminInfo.Password = saltPassword
	err = adminInfo.Save(c, tx)
	if err != nil {
		middleware.ResponseError(c, 2003, err)
	}
	// TODO: 需要引入修改密码后，退出登录的逻辑
	middleware.ResponseSuccess(c, "")
}

```



---

✅ GORM 自动处理时间戳字段

GORM（Go 的 ORM 框架）内置了对以下字段的自动处理：

|字段名|类型|作用|
|---|---|---|
|`CreatedAt`|`time.Time`|插入记录时自动设置当前时间|
|`UpdatedAt`|`time.Time`|每次更新记录时自动更新时间|
|`DeletedAt`|`gorm.DeletedAt`|软删除时自动设置删除时间|

只要你的 `Admin` 结构体中包含这些字段，并且字段名和类型符合 GORM 的约定，GORM 就会在执行 `Create()` 或 `Save()`、`Updates()` 等操作时自动填充这些字段。

---


### 6.服务管理

关于服务，我们需要做的API是一个查询+增删改查：
+ 查询服务：分页列出服务list
+ curd：实现增删改查服务
	+ HTTP服务有三类：`http+ip+端口`,`https+ip+ssl端口`,`http域名`
	+ grpc服务一类
	+ tcp代理一类

关于dto层和dao层的区别：
+ 在dao层结构体的结构体标签中，dao层独有的是类似于`gorm:"column:app_id"`的标签，并且字段的描述标签为`decription`
+ 在dto层结构体的结构体标签中，dto层独有的是`fomr:"app_id"`标签，表明其和表单之间的对应关系；还有`comment`字段，表示描述；还有一个`example`标签，用于在swagger文档中，显示字段的默认值；需要注意的是，不论在dto层的输入型结构体还是输出型结构体中，都有`form`标签，也可以使用example的标签


#### 6.1 服务列表+删除服务





关键的一句查询语句:`   query = query.Where("(service_name LIKE ? OR service_desc LIKE ?)", "%"+param.Info+"%", "%"+param.Info+"%")`

```go
query = query.Where("(service_name LIKE ? OR service_desc LIKE ?)", "%"+param.Info+"%", "%"+param.Info+"%")
```

---

🔍 逐部分解析

1. `query = query.Where(...)`

这是 GORM 的链式调用，用于构建 SQL 查询条件。`query` 是一个 `*gorm.DB` 类型的对象，调用 `Where` 方法会返回一个新的查询对象。

---

2. `"(service_name LIKE ? OR service_desc LIKE ?)"`

这是 SQL 查询条件的字符串部分，表示：

- 查询 `service_name` 或 `service_desc` 字段中**包含某个关键词**的记录。
- `?` 是占位符，GORM 会自动将后面的参数安全地填入，防止 SQL 注入。

---

3. `"%"+param.Info+"%"`

这是传入的参数部分，表示模糊匹配：

- `param.Info` 是用户传入的搜索关键词，比如 `"abc"`。
- 拼接成 `"%abc%"`，表示 SQL 中的 `LIKE` 匹配规则：**包含 abc 的任意字符串**。

---

🧠 举个例子

假设 `param.Info = "网关"`，那么这段代码等价于：

```sql
WHERE service_name LIKE '%网关%' OR service_desc LIKE '%网关%'
```

这会匹配所有 `service_name` 或 `service_desc` 中包含“网关”的记录。












#### 6.2 添加服务

添加服务的时候，稍微复杂的一个逻辑是需要进行校验，判断输入的数据是否合法:

+ 首先是前端的数据校验，就是判断数据是否合法，是否按照预定规则填写
	+ 还有逻辑上的校验，比如IP列表和权重必须要数量匹配
+ 其次是数据库的校验，添加服务的时候，不允许重复使用服务名、服务的ip和端口等资源

添加的是三类服务：`HTTP`,`TCP`,`gRPC`，这三类通过`LoadType`字段来区分

从rule上来讲，HTTP的独有字段比较多，要看的话可以查表；`TCP`的独有字段主要就是一个Port；`gRPC`的独有字段包括一个Port还有一个`header_transfor`

---

(1) 添加HTTP


那么以Http服务的添加为例，需要经过下面几个步骤：
+ 首先是添加`dao`层的数据模型，这里的结构体的每个字段需要和mysql中的数据表的每个字段一一对应
+ 然后是添加`dto`层的数据模型，这里的数据是从接口的`input`和`output`的角度来设计的，例如一个HTTP服务所需要的`input`大概就包括四张表的内容：
	+ `ServiceInfo`表
		+ ServiceName：服务名字段，必传+唯一+可以修改
		+ ServiceDesc：服务描述字段，不必穿+不唯一+可以修改
		+ 注：在添加服务的时候，我们不需要也没有办法去指定ServiceID，它是由数据库分配的。这一步也和下面的“写入数据库”的时候有关联
	+ `HTTPRule`表
		+ `RuleType/Rule/NeedHttps/NeedStripURI/...`以及很多字段
		+ 注：这里的Rule比较关键，必传+唯一
	+ `service_access_control`表(权限控制)
		+ 首先：这些权限控制字段是`HTTP`/`TCP`/`gRPC`都有的，它们所需要的数据类型也一样，可以实现对任何服务的控制
		+ `OpenAuth/BlackList/WhiteList/ClientipFlowLimit/ServiceFlowLimit`等字段
	+ `gateway_service_load_balance`表（负载均衡）
		+ 同样地，这个负载均衡字段也是所有服务都有的，用于实现负载均衡策略
		+ 还有一条额外的规则：IpList和WeightList字段的元素个数，**必须匹配**，否则无法通过校验（这里一定要注意是使用的\","英文逗号来分割，不是回车！）
		+ `RoundType/IpList/WeightList/...`
+ 然后添加`controller`层的业务逻辑
	+ 参数绑定：
	+ 参数校验：
	+ 参数写入：以事务的方式写入数据库





---



### 7.租户管理


7.1 租户添加

创建租户：验证规则为，32位密钥，非必填的内容；基于时间来生成md5密钥

租户的增删改查




### 8. 首页大盘


首先是拉取数据统计，便于前端的echart进行渲染
还有一个接口是流量统计和服务占比



## 第六章 前端开发


使用下面的命令，可以达到自动修补语法问题的目的：

```bash
npm run lint -- --fix
```

### 1.开发原则与技术选型

开发原则：
+ 最小知道：即使不懂前端知识点，仿造已有的功能就可以实现一些功能
+ 功能够用：实现基本的功能就行，包括增删改查，窗口跳转等

技术选型：
+ vue：已经是前端开发的半壁江山
+ 脚手架：vue-element-admin 按钮、元素等可以直接复用

已经常用的功能：
+ 登录、注销
+ 动态面包屑、页面tab切换、自适应收缩侧边栏
+ 表格：列表分页、搜索、按钮（可拓展弹窗、新页）
+ 兼容element-ui,echarts(百度插件)
---


🧹 清理工作

- 删除之前无用代码

🔗 接口更新

- 去掉 mock，改为使用真实接口
- 前端 `request` 模块适配新接口
- 设置 token 以支持鉴权请求


---

📘 项目功能开发笔记（二）

🔐 用户功能

- 登陆、退出、修改密码功能开发

🛠️ 管理界面开发

- 服务管理界面
- 租户管理界面
- 大屏展示界面



### 2.`vue-element-admin`项目精简

`src/router/index.js`：静态路由与动态路由

![[Pasted image 20250722165838.png]]



### 3.连接后端


(1)
初始的脚手架使用的是mock服务器


**Mock Server（模拟服务器）** 是一种用于**模拟后端接口返回数据**的工具
脚手架里的数据等都是使用mock来完成的，所以我们的第一步是需要修改api的位置


```js
  devServer: {
    port: port,
    open: true,
    overlay: {
      warnings: false,
      errors: true
    },
    before: require('./mock/mock-server.js') //Mock Server（模拟服务器） 是一种用于模拟后端接口返回数据的工具
  },
```

要修改到自己的后端，
+ 首先需要修改`.env.development`里的`VUE_APP_BASE_API`
+ 然后修改`vue.config.js`里的devserver，替换为proxy
+ 然后修改`src/utils/request.js`里的各类api，使其连接到后端(调整错误编码等)

修改proxy的端口是关键
target: `http://127.0.0.1:${8880}`, //注意浏览器上的请求URL是不准确的，需要因为是以代理的形式进行的请求，所以在浏览器上仍然会显示9527端口

![[Pasted image 20250723104814.png]]

图中的请求是正确的，但是因为api不对，所以有问题

注意：在vue的代码中，一定要习惯性的使用单引号，否则容易引起很多错误
+ \`:代表格式化的变量字符串
+ \':表示普通字符串

---


(2)


使用element来添加组件：添加一道分割线，通过设置选项`  <el-dropdown-item divided=true @click.native="logout">`
![[Pasted image 20250723151259.png]]

添加弹窗：基于脚手架的文档实现




🧪 变量写法的总结对比

| 写法                | 类型   | 是否推荐   | 说明                   |
| ----------------- | ---- | ------ | -------------------- |
| `:divided="true"` | 布尔值  | ✅ 推荐   | 正确绑定布尔值(加上冒号，改变变量类型) |
| `divided="true"`  | 字符串  | ⚠️ 不推荐 | 有些组件会识别，但不是布尔类型      |
| `divided=true`    | ❌ 错误 | ❌ 不合法  | 会导致语法错误              |






### 4.服务管理开发


（1）服务列表

从脚手架的官方的示例图标库中取一个图标，[链接]( https://panjiachen.github.io/vue-element-admin/#/icon/index)

复制后，粘贴到标签上：src/router/index.js
```js
  {
    path: '/service',
    component: Layout,
    redirect: '/service/list',
    children: [
      {
        path: 'list',
        component: () => import('@/views/service/list'),
        name: '服务列表',
        meta: { title: '服务列表', icon: 'component', affix: true }
      }
    ]
  }
```

主要的开发


页面+功能逻辑在：`src/view/service/list.view`，在这里定义页面和它对应的响应处理逻辑，包括增删改查
路由器配置在：`src/router/index.html`，- 定义 **URL 与组件的映射关系**，配置嵌套路由等，可以简单的理解为页面切换
向后端api发送请求在： `src/api/service.js`，定义向哪个后端api发送请求，并且输入query参数等





## 第七章 中间件开发

中间件的意义：
+ 避免成为if狂魔
+ 提高复用，**隔离业务**
+ 调用清晰，组合随意

洋葱结构来描述中间件原理：

![[Pasted image 20250725101242.png|666]]

中间件封装在路由上，路由是YRL请求分发的管理器
中间件选型：->责任链模式的实现
+ 基于链表构建中间件：缺点，实现复杂，调用不灵活
+ 使用方法数组构建中间件：控制灵活方便，推荐使用

实现思路（方法数组）：
+ 方法组装
	+ 构建中间件URL路由
	+ 构建URL的中间件方法数组
	+ 使用use方法整合路由与方法数组
+ 方法调用
	+ 构建方法请求逻辑
	+ 封装`http.Handler`接口与`http.Server`整合

![[Pasted image 20250725101622.png|666]]

![[Pasted image 20250725101724.png|666]]
怎么把中间件暴露给路由器，让路由器可以调用：
+ 实现ServeHTTP接口
	+ http.ResponseWriter
	+ req \*http.Request


---


### 7.1 一个中间件的开发示例：`SliceRouter`

实现了一个基于 `http.Handler` 的**HTTP 中间件路由系统（SliceRouter）**，支持分组、中间件链式调用、上下文管理等功能。

🧠 一、目标定位

- **目标**：开发一个适用于 TCP 和 HTTP 的通用中间件框架（当前是 HTTP 实现）
- **核心思想**：通过中间件链式调用，对请求进行统一处理（如鉴权、日志、限流等）

---

🧱 二、核心组件介绍

1. `SliceRouter` —— 路由器结构体
```go
type SliceRouter struct {
	groups []*SliceGroup
}
```
- 作用：存储所有路由组（`SliceGroup`），用于匹配 URL 前缀并执行对应的中间件链。

---

2. `SliceGroup` —— 路由组结构体
```go
type SliceGroup struct {
	*SliceRouter
	path     string       // 路由前缀
	handlers []HandlerFunc // 当前组的中间件函数列表
}
```
- 每个组可以绑定多个中间件（`Use()` 方法添加）
- 支持嵌套路由（继承 `SliceRouter`）

---

3. `HandlerFunc` —— 中间件函数类型
```go
type HandlerFunc func(*SliceRouterContext)
```
- 所有中间件都必须是这种函数签名
- 接收上下文对象，可在其中读写请求/响应/上下文数据

---

4. `SliceRouterContext` —— 上下文对象
```go
type SliceRouterContext struct {
	Rw  http.ResponseWriter
	Req *http.Request
	Ctx context.Context
	*SliceGroup
	index int8 // 控制中间件执行顺序
}
```

关键方法：

| 方法名 | 功能 |
|--------|------|
| `Next()` | 继续执行下一个中间件 |
| `Abort()` | 中断后续中间件执行 |
| `IsAborted()` | 判断是否被中断 |
| `Reset()` | 重置索引为 -1，准备重新执行 |
| `Get/Set` | 操作 `context.Context` 数据 |

---

5. `SliceRouterHandler` —— 最终对外暴露的 `http.Handler`

```go
type SliceRouterHandler struct {
	coreFunc func(*SliceRouterContext) http.Handler
	router   *SliceRouter
}
```

核心逻辑：
- 将原始请求封装成 `SliceRouterContext`
- 将最终业务处理函数也作为中间件加入链中
- 调用 `c.Next()` 启动整个中间件流程

---

🛠️ 三、关键方法详解

1. 创建路由和分组
```go
router := NewSliceRouter()
group := router.Group("/api")
```

2. 注册中间件
```go
group.Use(middleware1, middleware2)
```

3. 设置最终处理函数
```go
handler := NewSliceRouterHandler(func(c *SliceRouterContext) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World"))
	})
}, router)

http.ListenAndServe(":8080", handler)
```

4. 中间件执行机制
```go
func (c *SliceRouterContext) Next() {
	c.index++
	for c.index < int8(len(c.handlers)) {
		c.handlers[c.index](c)
		c.index++
	}
}
```
- 从 `index = -1` 开始递增
- 每次调用 `Next()` 执行下一个中间件
- 可在中间件中主动调用 `c.Next()` 实现前置/后置操作

---

⚙️ 四、设计亮点分析

✅ 优点：

1. **轻量灵活**：不依赖任何第三方库，纯原生实现。
2. **支持分组路由**：不同路径可挂载不同中间件。
3. **中间件控制能力强**：
   - 使用 `Abort()` 可以提前终止中间件链；
   - 使用 `Next()` 实现洋葱模型（先进后出）；
4. **上下文支持**：基于 `context.Context` 存储临时变量，线程安全。
5. **扩展性强**：可以通过封装 `HandlerFunc` 快速构建通用中间件。

---

📌 五、示例中间件编写

示例：日志中间件
```go
func Logger() HandlerFunc {
	return func(c *SliceRouterContext) {
		start := time.Now()
		defer func() {
			log.Printf("[%s] %s took %v", c.Req.Method, c.Req.URL.Path, time.Since(start))
		}()
		c.Next()
	}
}
```

使用方式：
```go
group.Use(Logger())
```


```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"your_project/middleware"
)

func main() {
	router := middleware.NewSliceRouter()
	apiGroup := router.Group("/api")

	apiGroup.Use(Logger(), Auth())

	handler := middleware.NewSliceRouterHandler(func(c *middleware.SliceRouterContext) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "Welcome to API")
		})
	}, router)

	log.Println("Server started at :8080")
	http.ListenAndServe(":8080", handler)
}

func Logger() middleware.HandlerFunc {
	return func(c *middleware.SliceRouterContext) {
		start := time.Now()
		defer func() {
			log.Printf("[%s] %s took %v", c.Req.Method, c.Req.URL.Path, time.Since(start))
		}()
		c.Next()
	}
}

func Auth() middleware.HandlerFunc {
	return func(c *middleware.SliceRouterContext) {
		token := c.Req.Header.Get("Authorization")
		if token != "Bearer secret" {
			http.Error(c.Rw, "Unauthorized", http.StatusUnauthorized)
			c.Abort()
			return
		}
		c.Next()
	}
}
```


---


### 7.2 降低压力：限流

(1) 限流的意义


高并发系统的三大利器：缓存、降级、限流

1. **缓存**
    - 作用：提升系统访问速度，增大处理容量。
    - 应用：为关键业务增加缓存，减少数据库或服务压力。
2. **降级**
    - 作用：在服务器压力剧增时，根据业务策略进行功能降级。
    - 目的：释放资源，保障核心业务正常运行。
3. **限流**
    - 作用：控制并发请求速率。
    - 处理方式：拒绝服务、排队等待、或触发降级策略。


限流的分类：

✅ 漏桶限流

- 每次请求时**计算桶流量**，超过阈值则降级请求。

![[Pasted image 20250725112131.png|333]]


✅ 令牌桶限流

- 每次请求时**从令牌桶里取令牌**，取不到则降级请求。
（本质上是生产者消费者模型，阻塞线程）
![[Pasted image 20250725112149.png|555]]

---


(2) `time/rate`限速器

标准库里已经有了基于**令牌桶限流**方法的限速器

三个方法：
+ `rate.NewLimiter(limit,burst)`
+ `Allow` 判断当前是否可以取到token
+ `Wait` 阻塞等待直到取到token
+ `Reserve`返回等待时间，再去取`token`


🧪 `Test_RateLimiter` 函数笔记

📌 使用组件

- `rate.NewLimiter(1, 5)`：创建一个**限速器**，速率为 1 次/秒，最大突发容量为 5 个令牌。

🔁 主循环逻辑（循环 100 次）

1. **等待令牌**
    
    ```Go
    l.Wait(ctx)
    ```
    
    - 阻塞直到获取到一个令牌，超时时间为 2 秒。
    - 如果超时或出错，会打印错误信息。
2. **预留令牌**
    
    ```Go
    r := l.Reserve()
    r.Delay()
    ```
    - 计算当前请求需要等待多久才能获得令牌。
3. **非阻塞判断**
    
    ```Go
    l.Allow() //判断当前是否可以取到token
    ```
    
    - 判断当前是否可以立即获取令牌（true/false）。

📝 输出内容

- 当前限速器配置（Limit 和 Burst）。
- 每次请求前后的状态（是否等待、延迟时间、是否允许）。



(3) `time/rate`的源代码


```go
type Limiter struct {
	limit Limit //每秒token数量
	burst int //桶数

	mu     sync.Mutex
	tokens float64 //令牌数量
	// last is the last time the limiter's tokens field was updated
	last time.Time //最后一次令牌更新时间
	// lastEvent is the latest time of a rate-limited event (past or future)
	lastEvent time.Time //最后一次限速时间的时间
}
```


(4) 网关集成限流

封装为中间件的写法

```go
func RateLimiter() func(c *SliceRouterContext) {
    l := rate.NewLimiter(r: 1, b: 2)
    return func(c *SliceRouterContext) {
        if !l.Allow() {
            c.Rw.Write([]byte(fmt.Sprintf(format: "rate limit:%v,%v", l.Limit(), l.Burst())))
            c.Abort()
            return
        }
        c.Next()
    }
}

```




🧪 `RateLimiter` 函数笔记（令牌桶限流）

📌 函数定义

```Go
func RateLimiter() func(c *SliceRouterContext)
```

- 返回一个用于限流的中间件函数，参数为 `*SliceRouterContext`。

✅ 限流器创建

```Go
l := rate.NewLimiter(r: 1, b: 2)
```

- 每秒生成 1 个令牌（`r: 1`）。
- 最大突发容量为 2 个令牌（`b: 2`）。

🔁 中间件逻辑

```Go
if !l.Allow() {
    // 拒绝请求
    c.Rw.Write([]byte(fmt.Sprintf("rate limit:%v,%v", l.Limit(), l.Burst())))
    c.Abort()
    return
}
c.Next()
```

- 如果当前没有令牌可用（`l.Allow()` 返回 false）：
    - 返回限流提示信息。
    - 中止请求处理。
- 如果令牌可用：
    - 执行下一个处理函数（`c.Next()`）。








### 7.3 过载保护：熔断与降级

熔断与降级是搭配使用的

+ 熔断的意义
	+ 当依赖的服务**已经出现故障**的时候，为了保证自身服务的正常运行，而不再访问依赖的服务，防止雪崩效应
+ 降级的意义
	+ 当服务器压力剧增的时候，根据业务策略降级，以此释放服务资源保证业务正常
		+ 自动降级：当服务器压力剧增，将网页恢复成上一次缓存快照的状态
		+ 手动降级：


---

#### <1> **熔断器** **Circuit Breaker**

熔断器的三种状态：
+ **关闭**状态：服务正常，维护失败率统计，达到失败率阈值时，转到开启状态
+ **开启**状态：调用fallback函数，一段时间后，进入半开启状态
+ **半开启**状态：尝试恢复服务
	+ 失败率高于阈值，则进入开启状态
	+ 失败率低于阈值，则进入关闭状态

![[Pasted image 20250725131709.png|666]]


---

#### <2> `hystrix-go`类库


+  **hystrix-go 是熔断、降级、限流集成类库**  
+ **hystrix-go 基本使用**  
+  **hystrix-go dashboard**  
+  **hystrix-go 核心源码**



🧪 Hystrix 熔断器测试笔记（Go）

---

🔧 核心组件

1. **启动 Hystrix Dashboard 监控服务**
```go
hystrixStreamHandler := hystrix.NewStreamHandler()
hystrixStreamHandler.Start()
go http.ListenAndServe(":8074", hystrixStreamHandler)
```
- 启动一个 HTTP 服务，监听端口 `8074`，用于实时监控 Hystrix 状态。

2. **配置熔断器参数**
```go
hystrix.ConfigureCommand("aaa", hystrix.CommandConfig{ ... })
```
- `Timeout`: 单次请求超时时间（毫秒）
- `MaxConcurrentRequests`: 最大并发数
- `SleepWindow`: 熔断后等待多久再尝试恢复（毫秒）
- `RequestVolumeThreshold`: 熔断判断的最小请求数
- `ErrorPercentThreshold`: 熔断判断的错误百分比阈值

---

🔁 测试逻辑

3. **循环调用 Hystrix 命令**
```go
for i := 0; i < 10000; i++ {
    err := hystrix.Do("aaa", func() error {
        if i == 0 {
            return errors.New("service error") // 模拟错误触发熔断
        }
        log.Println("do services")
        return nil
    }, nil)
    ...
}
```
- 第一次请求模拟错误，触发熔断。
- 后续请求打印日志，模拟正常服务调用。
- 如果熔断触发，打印错误并等待 1 秒。

---

🕒 延迟退出
```go
time.Sleep(100 * time.Second)
```
- 保持程序运行，便于观察熔断器行为和 Dashboard 数据。

---

**重要**：熔断器面板


hystrix-go dashboard

安装地址：  
https://github.com/mlabouardy/hystrix-dashboard-docker

现在也在我的github上fork了，并且可以方便的使用


---




#### <3> hystrix 流量控制


**Hystrix-go 核心源码 - 流量控制**

**1. `executorPool` 结构体**
`executorPool` 是 Hystrix-go 中用于实现流量控制的核心结构体，主要用于管理并发请求的限制。

```go
type executorPool struct {
    Name      string
    Metrics   *poolMetrics
    Max       int
    Tickets   chan *struct{}
}
```

- **字段说明**：
  - `Name`: 执行器池的名称，用于标识不同的执行器池。
  - `Metrics`: 指向 `poolMetrics` 的指针，用于记录和更新池的度量信息（如活跃请求数、错误率等）。
  - `Max`: 最大并发请求数，表示该池允许同时处理的最大请求数量。
  - `Tickets`: 一个通道（`chan *struct{}`），用于实现并发限制。每个请求需要从这个通道中获取一个“票”才能继续执行。

---

**2. `newExecutorPool` 函数**
`newExecutorPool` 函数用于创建一个新的 `executorPool` 实例。

```go
func newExecutorPool(name string) *executorPool {
    p := &executorPool{}
    p.Name = name
    p.Metrics = newPoolMetrics(name)
    p.Max = getSettings(name).MaxConcurrentRequests

    p.Tickets = make(chan *struct{}, p.Max)
    for i := 0; i < p.Max; i++ {
        p.Tickets <- &struct{}{}
    }

    return p
}
```

- **步骤说明**：
  1. **初始化 `executorPool` 实例**：
     - 创建一个新的 `executorPool` 对象 `p`。
     - 设置 `Name` 为传入的 `name`。
     - 初始化 `Metrics`，调用 `newPoolMetrics(name)` 创建一个度量对象。
     - 通过 `getSettings(name).MaxConcurrentRequests` 获取最大并发请求数，并赋值给 `Max`。

  2. **初始化 `Tickets` 通道**：
     - 使用 `make(chan *struct{}, p.Max)` 创建一个缓冲区大小为 `Max` 的通道 `Tickets`。
     - 循环 `Max` 次，向通道中放入 `&struct{}{}`，作为“票”。这些“票”代表可以并发执行的请求。

  3. **返回实例**：
     - 返回初始化好的 `executorPool` 实例。

---

**3. `Return` 方法**
`Return` 方法用于释放“票”，表示一个请求已经完成，可以释放对应的资源。

```go
func (p *executorPool) Return(ticket *struct{}) {
    if ticket == nil {
        return
    }

    p.Metrics.Updates <- poolMetricsUpdate{
        activeCount: p.ActiveCount(),
    }
    p.Tickets <- ticket
}
```

- **功能说明**：
  1. **检查 `ticket` 是否为空**：
     - 如果 `ticket` 为 `nil`，直接返回，不做任何操作。

  2. **更新度量信息**：
     - 将当前的活跃请求数（通过 `p.ActiveCount()` 获取）发送到 `Metrics.Updates` 通道，用于更新度量数据。

  3. **释放“票”**：
     - 将 `ticket` 放回 `Tickets` 通道，表示该请求已完成，可以被其他请求使用。
---

1. **核心结构**：
   - `executorPool`：管理**并发请求的核心结构**，包含名称、度量、最大并发数和“票”通道。
   - `Tickets` 通道：用于实现并发限制，缓冲区大小决定最大并发数。

2. **关键方法**：
   - `newExecutorPool`：初始化**执行器池**，设置最大并发数并预填充“票”。
   - `Execute`：提交任务，从 `Tickets` 通道获取“票”后执行任务。
   - `Return`：释放“票”，**更新度量**信息。

3. **流量控制原理**：
   - 使用通道的缓冲区实现并发限制，简单高效。
   - 通过“票”机制确保不会超过最大并发数。

4. **扩展性**：
   - 可以轻松扩展，添加更多的度量指标或动态调整并发数。


---

#### <4> 实时数据流



**1. 主要功能**
Hystrix-go 的实时数据流模块主要用于提供对 Hystrix 指标（如熔断器状态、线程池状态等）的**实时监控**。通过 HTTP 流的方式，客户端可以持续接收来自服务器的最新指标数据。

基于`Flush`的实现

---

**2. 关键代码分析**

**(1) `hystrix.NewStreamHandler()`**
```go
hystrixStreamHandler := hystrix.NewStreamHandler()
hystrixStreamHandler.Start()
```
- **作用**：
  - 创建一个新的 `StreamHandler` 对象，用于处理实时数据流请求。
  - 调用 `Start()` 方法启动该处理器，使其开始监听和处理数据流请求。

**(2) 启动 HTTP 服务**
```go
go http.ListenAndServe(net.JoinHostPort(host: "", lib.GetStringConf(key: "base.downgrade.monitorPort")), hystrixStreamHandler)
```
- **作用**：
  - 使用 Go 的标准库 `http` 包启动一个 HTTP 服务。
  - 监听指定的端口（通过配置项 `base.downgrade.monitorPort` 获取），并使用 `hystrixStreamHandler` 处理所有请求。
  - `net.JoinHostPort` 用于生成完整的主机地址和端口字符串。

**(3) `loop()` 函数**
```go
func (sh *StreamHandler) loop() {
    tick := time.Tick(1 * time.Second) //基于chan实现的定时器
    for {
        select {
        case <-tick:
            circuitBreakersMutex.RLock()
            for _, cb := range circuitBreakers {
                sh.publishMetrics(cb)
                sh.publishThreadPools(cb.executorPool)
            }
            circuitBreakersMutex.RUnlock()
        case <-sh.done:
            return
        }
    }
}
```
- **作用**：
  - 定义了一个无限循环，每隔 1 秒触发一次（通过 `time.Tick` 实现）。
  - 在每次触发时：
    1. 加锁 `circuitBreakersMutex`，确保并发安全。
    2. 遍历所有的熔断器（`circuitBreakers`），调用 `publishMetrics` 和 `publishThreadPools` 方法，将最新的指标数据发布到数据流中。
    3. 解锁 `circuitBreakersMutex`。
  - 如果接收到 `sh.done` 信号，则退出循环，停止数据流的推送。

**(4) `ServeHTTP()` 方法**
```go
func (sh *StreamHandler) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
    // Make sure that the writer supports flushing.
    f, ok := rw.(http.Flusher)
    if !ok {
        http.Error(rw, error: "Streaming unsupported!", http.StatusInternalServerError)
        return
    }

    events := sh.register(req)
    defer sh.unregister(req)

    notify := rw.(http.CloseNotifier).CloseNotify()

    rw.Header().Add("Content-Type", "text/event-stream")
    rw.Header().Set("Cache-Control", "no-cache")
    rw.Header().Set("Connection", "keep-alive")

    for {
        select {
        case <-notify:
            return
        case event := <-events:
            _, err := rw.Write(event)
            if err != nil {
                return
            }
            f.Flush()
        }
    }
}
```
- **作用**：
  - 处理 HTTP 请求，返回实时数据流。
  - **步骤**：
    1. **检查是否支持流式传输**：
       - 确保 `ResponseWriter` 支持 `Flush` 操作，否则返回错误。
    2. **注册请求**：
       - 调用 `sh.register(req)` 注册当前请求，获取事件通道 `events`。
       - 使用 `defer` 在函数结束时调用 `sh.unregister(req)`，清理资源。
    3. **设置响应头**：
       - 设置 `Content-Type` 为 `text/event-stream`，表示这是一个 Server-Sent Events (SSE) 流。
       - 设置 `Cache-Control` 为 `no-cache`，防止缓存。
       - 设置 `Connection` 为 `keep-alive`，保持长连接。
    4. **发送实时数据**：
       - 使用 `select` 监听两个通道：
         - `notify`：当客户端断开连接时，收到通知后退出循环。
         - `events`：从事件通道中读取最新数据，并通过 `rw.Write` 发送给客户端。
       - 调用 `f.Flush()` 立即刷新缓冲区，确保数据及时发送给客户端。

---

**3. 核心机制**

**(1) 数据流推送**
- **定时更新**：
  - 每隔 1 秒，`loop()` 函数会遍历所有熔断器，收集最新的指标数据，并通过 `publishMetrics` 和 `publishThreadPools` 方法推送到数据流中。
- **实时推送**：
  - 客户端通过 SSE 协议订阅数据流，服务器端通过 `Write` 和 `Flush` 方法实时推送数据。

**(2) 并发控制**
- **锁机制**：
  - 使用 `circuitBreakersMutex` 锁保护对 `circuitBreakers` 的访问，确保在多线程环境下数据的一致性。
- **信号退出**：
  - 通过 `sh.done` 通道实现优雅退出，避免资源泄漏。

**(3) 客户端支持检测**
- **流式传输支持**：
  - 在 `ServeHTTP` 中检查 `ResponseWriter` 是否实现了 `http.Flusher` 接口，确保客户端支持流式传输。

---

**4. 总结**

| **模块**               | **功能**                                                                 |
|------------------------|--------------------------------------------------------------------------|
| `NewStreamHandler()`   | 创建实时数据流处理器，负责推送 Hystrix 指标数据。                              |
| `ListenAndServe()`      | 启动 HTTP 服务，监听指定端口，处理实时数据流请求。                             |
| `loop()`               | 定时收集熔断器和线程池的指标数据，并通过数据流推送至客户端。                     |
| `ServeHTTP()`          | 处理 HTTP 请求，设置响应头，实时推送数据流，并检测客户端断开连接。              |

---

**5. 注意事项**

1. **性能优化**：
   - 定时推送间隔可以根据需求调整，默认为 1 秒。
   - 使用锁机制确保并发安全，但需注意锁的粒度和频率，避免性能瓶颈。

2. **客户端兼容性**：
   - 确保客户端支持 SSE 协议，否则需要额外处理不支持流式传输的情况。

3. **资源管理**：
   - 使用 `defer` 及时释放资源，避免内存泄漏或连接占用。





---



## 第八章 websocket与https等协议



### 8.1 `Websocket`协议


websocket分为两个部分：
+ `websocket`连接建立协议
+ `websocket`数据传输协议

<1> `websocket` 连接建立协议

+ **协议的地址是`ws://`开头的**
+ `Upgrade`字段调整为websocket
+ 返回的状态码是`101`，代表切换协议

![[Pasted image 20250725151957.png|666]]


---

<2> websocket 数据传输协议

![[Pasted image 20250725152203.png|666]]
**WebSocket 数据传输协议**

- **目的**：用于在**已建立的 WebSocket 连接上进行双向数据传输**。
- **过程**：
    - 在 WebSocket 连接建立后，客户端和服务器通过**二进制帧格式发送和接收数据**。
    - 每个数据帧包含头部信息（如操作码、掩码位等）和有效载荷。
- **特点**：
    - 使用二进制帧格式，支持文本、二进制、控制帧等多种类型的数据传输。
    - 支持心跳机制（Ping/Pong 帧），确保连接的可靠性。
    - 提供了更高效的数据传输方式，适合**实时通信**场景。

---


<3> `websocket`的`Connection Header`头的意义


**HTTP 请求中的 `Connection` 字段 (核心笔记)**

**作用**
控制当前 HTTP 事务完成后，网络连接的行为（保持、关闭或升级）。

**主要取值**

*   **`keep-alive`**:
    *   **含义**: 事务完成后保持连接打开，用于发送后续请求。
    *   **目的**: 减少建立新连接的开销，提高效率。
    *   **默认**: HTTP/1.1 默认行为。

*   **`close`**:
    *   **含义**: 事务完成后关闭连接。
    *   **目的**: 事务结束后立即断开连接。
    *   **默认**: HTTP/1.0 默认行为。

*   **`Upgrade`**:
    *   **含义**: 请求将当前连接升级到其他协议（如 WebSocket）。
    *   **配合**: 需要 `Upgrade` 头部指定目标协议。
    *   **目的**: 实现协议协商和切换。

---

**WebSocket 升级流程 (核心笔记)**

**步骤**
1.  **客户端请求**:
    *   发送 **HTTP GET** 请求。
    *   包含头部：`Connection: Upgrade` 和 `Upgrade: websocket`。
2.  **服务器响应**:
    *   若同意升级，返回 HTTP `101 Switching Protocols` 状态码。
    *   包含头部：`Connection: Upgrade` 和 `Upgrade: websocket`。

3.  **连接建立**:
    *   握手成功，连接从 HTTP 升级为 WebSocket，开始双向通信。

---

**WebSocket 数据帧 (核心笔记)**

**结构 (按字节顺序)**
1.  **字节 0**:
    *   `FIN` (1 bit): 标记是否为消息的最后一帧。
    *   `RSV1-3` (3 bits): 保留位，通常为 0。
    *   `Opcode` (4 bits): 定义帧类型 (如 0x1 文本, 0x2 二进制, 0x8 关闭, 0x9 Ping, 0xA Pong)。

2.  **字节 1**:
    *   `Mask` (1 bit): 标记数据是否使用掩码 (客户端发往服务器的帧必须置 1)。
    *   `Payload Length` (7 bits): 指示负载数据的长度。

3.  **后续字节 (可选)**:
    *   `Extended Payload Length`: 如果 `Payload Length` 为 126 或 127，则用后续 2 或 8 字节表示实际长度。
    *   `Masking Key`: 如果 `Mask` 为 1，则用 4 字节存储掩码密钥。
    *   `Payload Data`: 实际传输的数据。

---





附：如何理解第一代理

两两之间具有连接，不光是要注意把请求发送出去，**而是要保证connection给做好**




![[Pasted image 20250725152749.png|666]]


---


### 8.2 `https`与`http2`


(1) https 经过tls握手进行加密



![[Pasted image 20250725162758.png|666]]


**(2) https2和http1.1的区别**

+ HTTP/2采用二进制格式而非文本格式
+ HTTP/2使用一个连接可实现多路复用
+ 使用报头压缩，HTTP/2降低了开销
+ HTTP/2让服务器可以将响应主动“推送”到客户端缓存
+ 解决了队首阻塞的问题

![[Pasted image 20250725162929.png|777]]



---

**HTTP2的基本概念**：

+ 流：流是连接中的一个**虚拟信道**，可以承载双向的消息
+ 消息：是指逻辑上的 HTTP **消息**，比如请求、响应等
+ 帧：HTTP 2.0 通信的最小单位，每个帧包含帧首部，至少也会标识出当前帧所属的流，承载着特定类型的数据

![[Pasted image 20250725163438.png|777]]


此外，还有协议磋商机制：
+ 提问服务器是否支持http2不支持则降级为http1.1
+ 发起带有HTTP 2.0 Upgrade 首部的HTTP 1.1 请求
	+ 服务器拒绝升级，通过HTTP 1.1 返回响应
	+ 服务器接受HTTP 2.0 升级，切换到新分帧



http2的请求流程：
![[Pasted image 20250729094132.png|444]]

---


### 8.3 https和http2的代理实现


1.创建https/http2下游服务器

+ 使用http2函数，将协议升级为http2
+ 使用`ListenAndServeTLS`启用https加密，并设置证书和私钥


```go
func (r *RealServer) Run() {
    log.Println("Starting httpserver at " + r.Addr)
    mux := http.NewServeMux()
    mux.HandleFunc("/", r.HelloHandler)
    mux.HandleFunc("/base/error", r.ErrorHandler)
    server := &http.Server{
        Addr:         r.Addr,
        WriteTimeout: time.Second * 3,
        Handler:      mux,
    }
    
    go func() {
        http2.ConfigureServer(server, &http2.Server{})//指定要建立http2服务器
        log.Fatal(server.ListenAndServeTLS(testdata.Path("server.crt"), testdata.Path("server.key")))//第一个参数是证书，第二个参数是私钥
    }()
}

```


证书的设计由三种情况：
+ 服务器在外网，在国内向阿里云申请一个免费证书
+ 服务器在阿里云，备案后向阿里云申请证书
+ 服务器在内网，手动创建一个证书，搭建仅供内网使用的https


```bash
#CA私钥
openssl genrsa -out ca.key 2048
#CA数据证书
openssl req -x509 -new -nodes -key ca.key -subj "/CN=example1.com" -days 5000 -out ca.crt

#服务器私钥（默认由CA签发）
openssl genrsa -out server.key 2048
#服务器证书签名请求：Certificate Sign Request，简称csr (example1.com代表你的域名)
openssl req -new -key server.key -subj "/CN=example1.com" -out server.csr
#上面2个文件生成服务器证书 (days代表有效期)
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days 5000 #注意这里是同一行

```

实现的效果就是使用https的scheme，然后协议是http2.0，但是证书是无效的（自己签发的）
![[Pasted image 20250729103255.png|666]]


---


http2 的代理：

```go
//step 8 处理升级协议请求
// Deal with 101 Switching Protocols responses: (WebSocket, h2c, etc)
if res.StatusCode == http.StatusSwitchingProtocols {
    if !p.modifyResponse(nw, res, outreq) {
        return
    }
    p.handleUpgradeResponse(nw, outreq, res)
    return
}

//step 9 移除逐段头部
removeConnectionHeaders(res.Header)

for _, h := range hopHeaders {
    res.Header.Del(h)
}

```



## 第九章 服务发现





+  服务发现是指用注册中心来记录服务信息，以便其他服务快速查找已注册服务。
+ 服务发现分类：
	+ 客户端服务发现
	+ 服务端服务发现
+ 网关实现客户端服务发现




客户端服务发现：
![[Pasted image 20250729105634.png|555]]
服务发现模块维护可用的服务器的IP地址列表


服务端服务发现：
![[Pasted image 20250729110012.png|404]]
下游节点主动注册在**注册中心**，下游服务器保持长连接；
+ 一旦长连接断开，注册中心会删除对应的服务
+ 保持长连接，使得服务对单机可用

网关的服务发现：
![[Pasted image 20250729110108.png|404]]

客户端不需要关心服务器的地址与实现，客户端只需要关心网关的地址即可

---



### 9.1 `Zookeeper`基本知识

+ **zookeeper是一个分布式数据库**（程序协调库），也是Hadoop的子项目
+ 用**树状方式**来维护节点方数据的增删改查
+ **监听通知机制**：通过监听可以获取相应的消息事件



基于docker安装zookeeper:

```bash
docker pull zookeeper:3.8
```

```bash
docker run -d \
  --name zk-standalone \
  -p 2181:2181 \
  -p 2888:2888 \
  -p 3888:3888 \
  --restart always \
  zookeeper:3.8

```


```go
func main() {
	// 连接Zookeeper
	conn, _, err := zk.Connect([]string{"localhost:2181"}, 5*time.Second)
	if err != nil {
		// 错误处理
		fmt.Println("连接错误:", err)
		return
	}
	defer conn.Close()

	// 增
	path, err := conn.Create(
		"/test_tree",
		[]byte("tree_content"),
		int32(0),
		zk.WorldACL(zk.PermAll),
	)
	if err != nil {
		// 错误处理
		fmt.Println("创建节点错误:", err)
		return
	}
	fmt.Println("创建节点路径:", path)

	// 查
	nodeValue, dStat, err := conn.Get("/test_tree")
	if err != nil {
		// 错误处理
		fmt.Println("获取节点错误:", err)
		return
	}
	fmt.Println("nodeValue:", string(nodeValue))

	// 改
	dStat, err = conn.Set(
		"/test_tree",
		[]byte("new_content"),
		dStat.Version,
	)
	if err != nil {
		// 错误处理
		fmt.Println("更新节点错误:", err)
		return
	}

	// 删除前重新获取stat（避免版本冲突）
	_, dStat, err = conn.Get("/test_tree")
	if err != nil {
		fmt.Println("获取节点错误:", err)
		return
	}

	err = conn.Delete("/test_tree", dStat.Version)
	if err != nil {
		// 错误处理
		fmt.Println("删除节点错误:", err)
		return
	}

	// 验证存在
	hasNode, _, err := conn.Exists("/test_tree")
	if err != nil {
		// 错误处理
		fmt.Println("检查节点存在错误:", err)
		return
	}
	fmt.Println("node Exist:", hasNode)
}

```


---


### 9.2 zookeeper核心功能


**<1> 监听子节点变化**

下游服务执行regiser方法

循环监听path的子节点的更新
+ path:需要监听的 ZooKeeper 路径。

```go
func (z *ZkManager) WatchServerListByPath(path string) (chan []string, chan error)
{
	snapshots := make(chan []string) //子节点快照的通道
	errors := make(chan error) //错误信息的通道
...
}
```


使用`zookeeper`:
```go
//：创建 ZooKeeper 管理器并连接到指定的 ZooKeeper 服务器。
zkManager := zookeeper.NewZkManager([]string{"127.0.0.1:2181"})
zkManager.GetConnect()
defer zkManager.Close()

//获取初始节点列表
zlist, err := zkManager.GetServerListByPath(path: "/rs_server")
fmt.Println("server node:", zlist)
if err != nil {
    log.Println(err)
}
//动态监听节点变化
chanList, chanErr := zkManager.WatchServerListByPath(path: "/rs_server")
go func() {
    for {
        select {
        case changeErr := <-chanErr:
            panic(changeErr)
        case changedList := <-chanList:
            fmt.Println("watch node changed")
            fmt.Println(changedList)
        }
    }
}()

```

**注册临时节点:**

```go
// 创建临时节点
func (z *zkManager) RegistServerPath(nodePath, host string) (err error) {
    ex, _, err := z.conn.Exists(nodePath)
    if err != nil {
        fmt.Println("Exists error", nodePath)
        return err
    }
    if !ex {
        // 临时节点
        subNodePath := nodePath + "/" + host
        ex, _, err = z.conn.Exists(subNodePath)
        if err != nil {
            fmt.Println("Exists error", subNodePath)
            return err
        }

        if !ex {
        //持久化节点：如果不是持久化节点会怎么样？
            _, err = z.conn.Create(subNodePath, nil, zk.FlagEphemeral,
                zk.WorldACL(zk.PermAll))
            if err != nil {
                fmt.Println("Create error", subNodePath)
                return err
            }
        }
    }
    return nil
}
func main() {
	//获取zk节点列表
    zkManager := zookeeper.NewZkManager([]string{"127.0.0.1:2181"})
    zkManager.GetConnect()
    defer zkManager.Close()
    i := 0
    for {
        zkManager.RegistServerPath(nodePath: "/real_server", fmt.Sprint(i))
        fmt.Println("Register", i)
        time.Sleep(5 * time.Second)
        i++
    }
    ...
}

```

**监听节点变化:**


```go
// 获取节点内容
zc, _, err := zkManager.GetPathData(nodePath: "/rs_server_conf")
if err != nil {
    log.Println(err)
}
fmt.Println("get node data:")
fmt.Println(string(zc))

// 动态监听节点内容
dataChan, dataErrChan := zkManager.WatchPathData(nodePath: "/rs_server_conf")
go func() {
    for {
        select {
        case changeErr := <-dataErrChan:
            panic(changeErr)
        case changedData := <-dataChan:
            fmt.Println("WatchGetData changed")
            fmt.Println(string(changedData))
        }
    }
}()

```



具体的可以看
```bash
demo/proxy/zookeeper/write/main.go
demo/proxy/zookeeper/watch/main.go
```
这两个文件的实现

---




### 9.3 网关实现服务发现的原理



![[Pasted image 20250729135439.png|404]]

<1> 服务器注册zkp


```go
func (r *RealServer) Run() {
    log.Println("Starting httpserver at " + r.Addr)
    mux := http.NewServeMux()
    mux.HandleFunc("/", r.HelloHandler)
    mux.HandleFunc("/base/error", r.ErrorHandler)
    server := &http.Server{...}
	//协程异步处理
    go func() {
        // 注册zk节点
        zkManager := zookeeper.NewZkManager([]string{"127.0.0.1:2181"})
        err := zkManager.GetConnect()
        if err != nil {...}
        defer zkManager.Close()
        
        err = zkManager.RegistServerPath("/real_server", r.Addr)
        if err != nil {
            fmt.Printf("regist node error: %s ", err)
            return
        }
        
        zlist, err := zkManager.GetServerListByPath("/real_server")
        fmt.Println(zlist)
        
        log.Fatal(server.ListenAndServe())
    }()
}

```


<2> 服务器删除

当下游服务停止时，zookeeper会自动检测到，并且删除该服务


例子可以自行测试



---


### 9.4 观察者模式构建负载均衡


![[Pasted image 20250729171149.png|666]]


📁 **本实例目录**：`proxy/load_balance/config_test.go`

```go
// 更新配置时，通知监听者也更新
func (s *LoadBalanceZkConf) WatchConf() {
    zkManager := zookeeper.NewZkManager(s.zkHosts)
    zkManager.GetConnect()
    fmt.Println("watchConf")
    chanList, chanErr := zkManager.WatchServerListByPath(s.path)
    
    go func() {
        defer zkManager.Close()
        for {
            select {
                case changeErr := <-chanErr:
                    fmt.Println("changeErr", changeErr)
                case changedList := <-chanList:
                    fmt.Println("watch node changed")
                    s.UpdateConf(changedList)
            }
        }
    }()
}
```

当 ZooKeeper 中的服务列表发生变化时，自动触发配置更新，并通知监听者进行同步更新。


```go
func TestNewLoadBalanceObserver(t *testing.T) {
    moduleConf, err := NewLoadBalanceZkConf(
        format: "rs_server",
        path: "/rs_server",
        []string{"127.0.0.1:2182"},
        map[string]string{"127.0.0.1:2003": "20"})
    if err != nil {
        panic(err)
    }
    loadBalanceObserver := NewLoadBalanceObserver(moduleConf)
    moduleConf.Attach(loadBalanceObserver) //负载均衡观察者
    moduleConf.UpdateConf([]string{"122.11.11"})
}

```

设置一个struct为`Observer`，成员包括一个接口，只有当实现了这个接口，才为观察者


---


### 9.5 负载均衡配置`LoadBalanceConf`与负载均衡器整合

📁 **本实例目录**：`demo/proxy/load_balance_service_discovery/main.go`

```go
func LoadBalanceFactorWithConf(lbType LbType, mConf LoadBalanceConf) LoadBalance {
    // 观察者模式
    switch lbType {
    case LbRandom:
        ...
    case LbConsistentHash:
        ...
    case LbRoundRobin:
        ...
    case LbWeightRoundRobin:
        lb := &WeightRoundRobinBalance{}
        lb.SetConf(mConf)
        mConf.Attach(lb)
        return lb
    default:
        lb := &RandomBalance{}
        lb.SetConf(mConf)
        mConf.Attach(lb)
        return lb
    }
}

```

服务发现效果：动态提供服务（工厂模式）
+ 无下游服务器：无法获取数据
+ 有一台下游服务器：正常提供服务
+ 有多台下游服务器：根据负载均衡策略，选择一台服务器提供服务
注意的是：上面的情况都是动态的，也就是实时更新连接到下游服务器的状态


---


### 9.3 客户端服务发现实现


![[Pasted image 20250730095327.png|666]]


+ 下游服务器启动时无需进行任何操作（程序无需做太多的处理）
+ 观察者模式构建负载均衡配置`LoadBalanceConf`
+ 负载均衡配置固定时间频率检测下游节点健康状况（心跳探测）


```go
func NewLoadBalanceCheckConf(format string,
conf map[string]string) (*LoadBalanceCheckConf, error) {
    aList := []string{}
    // 默认初始化
    for item, _ := range conf {
        aList = append(aList, item)
    }
    mConf := &LoadBalanceCheckConf{format: format, activeList: aList, confIpWeight: conf}
    mConf.WatchConf() //配置监听起来
    return mConf, nil
}
// 更新配置时，通知监听者也更新
func (s *LoadBalanceCheckConf) WatchConf() {
    fmt.Println("watchConf")
    go func() {
        confIpErrNum := map[string]int{}
        for {
            changedList := []string{}
            for item, _ := range s.confIpWeight {
            //简单的使用dial来进行检测：可以拓展到使用status code进行检测
                conn, err := net.DialTimeout("tcp", item, time.Duration(public.DefaultCheckTimeout)*time.Second)
                if err == nil { ... }
                if err != nil { ... } //记录错误信息
                if confIpErrNum[item] < public.DefaultCheckMaxErrNum {
                    changedList = append(changedList, item)
                }
            }
            //排序，便于比较
            sort.Strings(changedList) 
            sort.Strings(s.activeList)
            if !reflect.DeepEqual(changedList, s.activeList) { 
                s.UpdateConf(changedList) //观察者模式，更新配置
            }
            time.Sleep(time.Duration(public.DefaultCheckInterval) * time.Second)
        }
    }()
}
func main() {
    mConf, err := load_balance.NewLoadBalanceCheckConf(
        format: "http://%s/base",
        map[string]string{"127.0.0.1:2003": "20", "127.0.0.1:2004": "20"})
    if err != nil {
        panic(err)
    }
    
    rb := load_balance.LoadBalanceFactorWithConf(
        load_balance.LbWeightRoundRobin, mConf)
    proxy := proxy2.NewLoadBalanceReverseProxy(
        &middleware.SliceRouterContext{}, rb)
    log.Println("Starting httpserver at " + addr)
    log.Fatal(http.ListenAndServe(addr, proxy))
}



```



实现的效果：
+ 先关闭下游服务器
+ 网关经过服务发现，当前可用的下游服务器为0，更新配置
+ 开启两台下游服务器
+ 网关服务发现，当前可用的下游服务器为2台，自动更新负载均衡配置


---


## 第十章 HTTP代理服务器(项目实战)


重置标题：
+ 10-1：项目实战：三种代理服务器实现
+ 10-2 10-4:  HTTP与HTTPS代理服务器的实现
+ 10-5 : HTTP服务获取中间件
+ 10-6~10-9 HTTP服务代理中间件
+ 10-10：负载均衡配置
+ 10-11~10-13 ：header头的转换中间件与strip-uri
+ 10-14: strip_uri与url_rewrite中间件
+ 10-15: 白名单与黑名单中间件
+ 10-16~10-18：
	+ 10-16:这一集似乎缺失了，主要是配置`redis`和`redis_flow_count.go` ，前者是redis执行，后者是redis流量统计
	+ redis流量统计中间件
+ 10-19~10-20：流量统计效果实现+限流
+ 10-21:限流业务逻辑+中间件
+ 10-22: HTTP服务压力测试






---

<1> HTTP代理服务器实现

![[Pasted image 20250730104927.png|666]]


![[Pasted image 20250730104941.png|666]]

**开发流程**：
+ 接入层、代理层的实现
	+ 代码可与后台管理业务逻辑混用
	+ 构建代码逻辑层次
	+ 构建HTTP、HTTPS代理配置与启停方法
	+ 构建服务中间件
	+ 加载服务配置到内存中->快速进行下一步流程
	+ 构建接入中间件
	+ 单例模式：负载均衡器、连接池（保证不会出现重复的开销）
	+ 构建反向代理
+ 请求重写层实现
+ 权限控制层
+ 流量控制层

---



### 10.1 HTTP代理服务器开发

代理服务器需要和后端功能隔离开，不要和后端功能的中间件放在一起

> 这里的意思是基于微服务框架，后台管理服务器只有一个，但是网关的代理服务器可以有很多个。但是这两种不同类型的业务，都放在一套代码里面，所以使用`endpoint`这个参数来隔离开，并且在业务逻辑上也完全分离，只是部分地复用一些后端功能的查数据库的代码

对应关系：
+ dashboard：后端管理员后台
+ server：代理服务器

仿造httpserver，重构main函数

```go

// http://127.0.0.1:8880/swagger/index.html ：swagger的地址
func main() {

	flag.Parse()
	if *endpoint == "" {
		flag.Usage() //自动打印错误提示
		os.Exit(1)
	}

	if *endpoint == "dashboard" {
		//后端：后台管理+大盘的业务逻辑
		// 如果configPath为空，那么会从命令行中读取
		lib.InitModule("./conf/dev/", []string{"base", "mysql", "redis"}) //调用的是测试分支的config
		defer lib.Destroy()
		router.HttpServerRun()
		// 优雅关闭：监听信号，关闭Go应用程序
		quit := make(chan os.Signal)
		signal.Notify(quit, syscall.SIGKILL, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		router.HttpServerStop()
	} else {
		// 网关：代理服务器的逻辑

		lib.InitModule("./conf/dev/", []string{"base", "mysql", "redis"}) //调用的是测试分支的config
		defer lib.Destroy()
		log.Println("start server")
		go func() {
			// 协程的方式启动
			http_proxy_router.HttpServerRun()
		}()

		go func() {
			// 协程的方式启动
			http_proxy_router.HttpsServerRun()
		}()

		// 优雅关闭：监听信号，关闭Go应用程序
		quit := make(chan os.Signal)
		signal.Notify(quit, syscall.SIGKILL, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		http_proxy_router.HttpServerStop()
	}

}
```


重新创建了`http_proxy_router`目录

+ HttpsServerRun：启动https代理服务器`http://127.0.0.1:8891/ping`
+ HttpServerRun：启动http代理服务器 `https://127.0.0.1:4433/ping`
+ 


---


### 10.2 服务加载中间件

设计一个中间件，实现服务启动时，加载所有的service到内存的map和slice
后续的所有服务，通过HTTPAccessMode中间件来实现可用性检验
支持两种模式，前缀匹配和域名匹配：

+ 前缀模式：http://127.0.0.1:8891/atest ->端口+前缀
+ 域名模式： curl test.com:8891/abcd


```bash
[GIN-debug] GET    /ping                     --> project/http_proxy_router.InitRouter.func1 (5 handlers)
2025/07/30 14:39:57  [INFO] HTTP proxy run::8891
2025/07/30 14:43:31 host: test.com
2025/07/30 14:43:31 matched service : {"info":{"id":59,"load_type":0,"service_name":"test.com:8080","service_desc":"测试域名接入","update_at":"2020-04-18T20:29:13+08:00","create_at":"2020-04-18T22:54:14+08:00","is_delete":0},"http_rule":{"id":178,"service_id":59,"rule_type":1,"rule":"test.com","need_https":0,"need_strip_uri":1,"need_websocket":1,"url_rewrite":"","header_transfor":"add headername headervalue"},"tcp_rule":null,"grpc_rule":null,"load_balance":{"id":187,"service_id":59,"check_method":0,"check_timeout":2,"check_interval":5,"round_type":2,"ip_list":"127.0.0.1:2003,127.0.0.1:2004","weight_list":"50,50","forbid_list":"","upstream_connect_timeout":0,"upstream_header_timeout":0,"upstream_idle_timeout":0,"upstream_max_idle":0},"access_control":{"id":187,"service_id":59,"open_auth":1,"black_list":"127.0.0.1","white_list":"","white_host_name":"","clientip_flow_limit":2,"service_flow_limit":3}}
[GIN] 2025/07/30 - 14:43:31 | 404 |     451.864µs |       127.0.0.1 | GET      "/abcd"
```



这里的服务加载，每次将查询sql后的数据，缓存在内存的slice与map中，出现了一个问题是如果数据库被dashboard更新，那么内存中的缓存数据是不会自动更新的
所以这里先暂时用这种方式，**后面会使用redis的发布与订阅来完整的替换这个模块**，实现自动更新


---


### 10.3 反向代理中间件


实现部分：
+ `dao/service_load_balance`：写业务逻辑，实现对数据库数据的拉取与缓存
+ `http_proxy_middleware`：写中间件，实现对服务可用性的检测、对反向代理服务的调用
+ `http_reverse_proxy`：实际的反向代理逻辑，向下游服务器发起请求，向客户端返回响应
+ `reverse_proxy`：反向代理业务层，负责解析负载均衡，以及transport的处理











实现效果：

基于real server进行测试:

📁 目录路径：
`gateway_demo → demo → proxy → real_server`

轮询方式：
![[Pasted image 20250730162837.png]]


服务启动和服务发现测试：





```bash
Error #01: get next addr fail
UpdateConf [127.0.0.1:2003 127.0.0.1:2004]
Update get check conf: [http://127.0.0.1:2003/test_http_string,50 http://127.0.0.1:2004/test_http_string,50]
conf.GetConf() [http://127.0.0.1:2003/test_http_string,50 http://127.0.0.1:2004/test_http_string,50]
```


超时测试：在下游服务器sleep，使得上游服务器的超时时间有效
![[Pasted image 20250731164230.png]]


---


### 10.4 请求重写层实现


- **header头转换**
- **strip_uri功能**
- **url地址重写功能**


<1> header头转换

在前端界面上，输入header头转换的字段，访问代理服务器，可以拿到数据


![[Pasted image 20250801103954.png|888]]
![[Pasted image 20250801104022.png]]

输入的形式是`[操作] [key] [value]`

+ 支持的操作：
	+ add : 增加字段
	+ del : 删除字段

例如 `del Accept 111` ，注意最后一个“111"是空值

![[Pasted image 20250801104230.png]]




---

<2> strip uri的实现

目标：实现uri的重写

访问地址： `http://127.0.0.1:8080/test_http_string/abbb` //注意，这里的代理服务器地址是8080，我设置的是8891
经过代理服务器后，重定向到： `http://127.0.0.1:2004/abbb` //这里的2004端口是下游的realserver，也就是只保留除去代理服务器前缀的剩余内容



<3> uri rewrite的实现

![[Pasted image 20250801114114.png]]

`http_url_rewrite`的功能实现，基于正则表达式：`^/abcd(.*) /dcba$1`


---



### 10.5 `redis`流量统计

<1> 基于redis的流量统计

`redis`的配置在`public/redis.go`里，主要是获取连接等

关键在于redis_flow_count的流量统计：

```json
请求到达 → Increase() → TickerCount(内存) 
    ↓(定时)
读取TickerCount → Redis(INCRBY) 
    ↓
计算QPS ← Redis(GET) ← TotalCount
```

- 使用原子操作避免锁竞争
- Redis管道批量操作减少网络开销
- 内存计数减少Redis访问频率



实现效果：


![[Pasted image 20250801140600.png]]

支持http和https的数据


---

<2> 将流量统计结果，显示在dashboard



在controller层修改，将QPS等字段写入数据库

![[Pasted image 20250801141419.png]]



小流量的动态压测工具：
```bash
ab -n1000 -c20 http://127.0.0.1:8891/test/http/abcd
```

实现了大盘：

![[Pasted image 20250801155707.png|888]]



---



### 10.6 限流的单例



在压测的时候，刷新网页，即可看到限流的效果

```bash
ab -n100 -c10 http://127.0.0.1:8891/test/http/abcd
```

手动使用curl也可以，将限流数设置为2，慢慢调就可以


```json
{
  "errno": 5004,
  "errmsg": "client flow limite : 2 ; client ip : ::1",
  "data": "",
  "trace_id": "c0a80367688c7fe04772f0be8e7cddb0",
  "stack": "project/http_proxy_middleware.HTTPFlowLimitMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_flow_limit.go:52\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/http_proxy_middleware.HTTPFlowCountMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_flow_count.go:48\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/http_proxy_middleware.HTTPAccessModeMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_access_mode.go:27\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/middleware.RequestLog.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/middleware/request_log.go:59\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/middleware.RecoveryMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/middleware/recovery.go:33\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.CustomRecoveryWithWriter.func1\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/recovery.go:102\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.LoggerWithConfig.func1\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/logger.go:249\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.serveError\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:688\ngithub.com/gin-gonic/gin.(*Engine).handleHTTPRequest\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:681\ngithub.com/gin-gonic/gin.(*Engine).ServeHTTP\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:600\nnet/http.serverHandler.ServeHTTP\n\t/usr/local/go/src/net/http/server.go:3301\nnet/http.(*conn).serve\n\t/usr/local/go/src/net/http/server.go:2102\nruntime.goexit\n\t/usr/local/go/src/runtime/asm_amd64.s:1700"
}
```



```json
{"errno":5002,"errmsg":"service flow limite : 2","data":"","trace_id":"c0a80367688c80585d860659b93790b0","stack":"project/http_proxy_middleware.HTTPFlowLimitMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_flow_limit.go:35\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/http_proxy_middleware.HTTPFlowCountMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_flow_count.go:48\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/http_proxy_middleware.HTTPAccessModeMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/http_proxy_middleware/http_access_mode.go:27\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/middleware.RequestLog.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/middleware/request_log.go:59\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\nproject/middleware.RecoveryMiddleware.func1\n\t/home/cyan/Go_Projects/Go_MSA_gateway/middleware/recovery.go:33\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.CustomRecoveryWithWriter.func1\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/recovery.go:102\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.LoggerWithConfig.func1\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/logger.go:249\ngithub.com/gin-gonic/gin.(*Context).Next\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/context.go:185\ngithub.com/gin-gonic/gin.serveError\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:688\ngithub.com/gin-gonic/gin.(*Engine).handleHTTPRequest\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:681\ngithub.com/gin-gonic/gin.(*Engine).ServeHTTP\n\t/home/cyan/go/pkg/mod/github.com/gin-gonic/gin@v1.10.1/gin.go:600\nnet/http.serverHandler.ServeHTTP\n\t/usr/local/go/src/net/http/server.go:3301\nnet/http.(*conn).serve\n\t/usr/local/go/src/net/http/server.go:2102\nruntime.goexit\n\t/usr/local/go/src/runtime/asm_amd64.s:1700"}
```



---




### 10.7 压力测试benchmark



<1>  macbook示例



**压测机**: MacBook Pro
**处理器**: 2.8 GHz Intel Core i5
**内存**: 8 GB 1600 MHz DDR3

| 压测对象          | 压测命令                                     | QPS    |
| ------------- | ---------------------------------------- | ------ |
| 纯 Go 服务器      | `wrk -t30 -c600 -d30s --latency ":2003"` | 30,000 |
| Go Gateway 代理 | `wrk -t30 -c600 -d30s --latency ":8080"` | 1,000  |
| Nginx 代理      | `wrk -t30 -c600 -d30s --latency ":8022"` | 500    |

**说明**:
*   **纯 Go 服务器**: 直接对后端 Go 服务进行压测。
*   **Go Gateway 代理**: 通过你开发的 Go 网关代理访问后端服务并进行压测。
*   **Nginx 代理**: 通过 Nginx 代理访问后端服务并进行压测。
*   **QPS **(Queries Per Second) 在相同硬件和压测条件下（30秒，30个线程，600个并发连接），纯 Go 服务性能最高，自研网关代理性能约为纯 Go 服务的 3.3%，Nginx 代理性能约为纯 Go 服务的 1.7%。这表明网关本身引入了显著的性能开销。

视频结果：
+ 纯go：20k左右


---

<2>  我的压测

服务器配置：

```bash
cyan@cyan-debian-server:~$ neofetch
       _,met$$$$$gg.
    ,g$$$$$$$$$$$$$$$P.
  ,g$$P"     """Y$$.".        cyan@cyan-debian-server 
 ,$$P'              `$$$.     ----------------------- 
',$$P       ,ggs.     `$$b:   OS: Debian GNU/Linux 11 (bullseye) x86_64 
`d$$'     ,$P"'   .    $$$    Host: 10C0A02QCD ThinkCentre E73 
 $$P      d$'     ,    $$P    Kernel: 5.10.0-35-amd64 
 $$:      $$.   -    ,d$$'    Uptime: 9 days, 10 hours, 24 mins 
 $$;      Y$b._   _,d$P'      Packages: 2509 (dpkg) 
 Y$$.    `.`"Y$$$$P"'         Shell: bash 5.1.4 
 `$$b      "-.__              Resolution: 1920x1080 
  `Y$$                        Terminal: node 
   `Y$$.                      CPU: Intel i5-4460S (4) @ 3.400GHz 
     `$$b.                    GPU: NVIDIA GeForce GT 720 
       `Y$$b.                 GPU: Intel HD Graphics 
          `"Y$b._             Memory: 3596MiB / 11878MiB 
              `"""

```




先做优化点：

+ 优化点1：`gin.Default`替换成`gin.New()`，在http_proxy_router 
+ 优化点2：`reverse_proxy/http_reverse_proxy.go`中，注释掉`modifyFunc`相关的内容














(1) 纯go服务器压测 real_server

```bash
wrk -t30 -c600 -d30s --latency "http://127.0.0.1:2003/test/http/abc"
```
注意最后的URL要写全



```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ wrk -t30 -c600 -d30s --latency "http://127.0.0.1:2003"
Running 30s test @ http://127.0.0.1:2003
  30 threads and 600 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency     8.76ms   10.30ms 143.40ms   90.00%
    Req/Sec     3.02k     1.32k   22.42k    88.55%
  Latency Distribution
     50%    6.33ms
     75%    9.98ms
     90%   19.06ms
     99%   50.67ms
  2711413 requests in 30.10s, 618.01MB read
Requests/sec:  90086.04
Transfer/sec:     20.53MB
```





(2) 代理服务器压测


```bash
wrk -t30 -c600 -d30s --latency "http://127.0.0.1:8891/test/http/abcd"
```




```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ wrk -t30 -c600 -d30s --latency "http://127.0.0.1:8891/test/http/abcd"
Running 30s test @ http://127.0.0.1:8891/test/http/abcd
  30 threads and 600 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency   169.30ms   54.42ms 482.42ms   72.24%
    Req/Sec   118.74     40.40   252.00     63.66%
  Latency Distribution
     50%  154.40ms
     75%  202.03ms
     90%  245.58ms
     99%  333.16ms
  106305 requests in 30.09s, 182.80MB read
Requests/sec:   3532.36
Transfer/sec:      6.07MB
```










## 第十一章 租户管理

目录记录：
+ 11-1：基于oauth的租户管理概述
+ 11-2：基于postman等工具，设计租户管理服务
+ 11-3：开发dao层的租户管理
+ 11-4：基于jwt的token开发
+ 11-5：租户管理中间件开发(代理服务器端)
+ 11-6：租户流量统计中间件
+ 11-7：租户qps限流中间件



OAuth2.0 第三方发令牌处理方式对比表

| **授权方式**  | **处理方式简述**                | **Token 发送方式**          | **主要特点**         | **复杂度** | **最经典的应用场景**                   |
| --------- | ------------------------- | ----------------------- | ---------------- | ------- | ------------------------------ |
| **授权码方式** | 前端跳转认证服务器 + 后端认证          | 后端从认证服务器获取 Token        | 安全性高，适合 Web 应用   | 高       | 微信扫码公众号登录、网页应用（如 GitHub 登录）    |
| **隐藏式**   | 前端跳转认证服务器 + 前端认证（ajax 请求） | 前端直接从认证服务器获取 Token      | 简单便捷，适合单页应用（SPA） | 低       | 单页应用（如 React/Vue 项目）           |
| **密码式**   | 后端通过账号 + 密码认证，基于单用户       | 后端直接用账号密码向认证服务器请求 Token | 直接有效，但安全性较低      | 中       | 内部系统（如公司 OA 登录）                |
| **凭证式**   | 后端通过凭证认证，基于租户             | 后端使用凭证向认证服务器请求 Token    | 适用于企业级应用，基于租户管理  | 高       | 企业 SaaS 平台（如 Salesforce 多租户登录） |
项目使用凭证式开发


利用postman进行测试：

![[Pasted image 20250802153420.png]]

![[Pasted image 20250802153458.png|777]]



```json
{
    "errno": 0,
    "errmsg": "",
    "data": {
        "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE1ODk0Mzk4MDYsImlzcyI6ImFwcF9pZF9iIn0.F5WvIJ3Eb10wBwaRDDd_jhSYcKsVCQRBihfDrXy4mBAmk",
        "expires_in": 3600,
        "token_type": "Bearer",
        "scope": "read_write"
    },
    "trace_id": "ac182a1e5ebced3ed5882dc81900fbb0",
    "stack": null
}
```


---



​

1. ​**​JWT 认证流程​**​
    
    ```
    graph LR
    A[Client] -->|1. 账号密码| B[Server]
    B -->|2. 生成JWT Token| A
    A -->|3. Header携带Token| B
    B -->|4. 中间件校验Token| C{校验结果}
    C -->|成功| D[返回接口数据]
    C -->|失败| E[拒绝请求]
    ```
    
2. ​**​关键功能实现​**​
    
    - ​**​核心接口​**​  
        ⇥ `JWT Token生成接口`
    - ​**​中间件封装​**​（3类）：  
        ⇥ `JWT验证中间件`：校验Token有效性  
        ⇥ `统计中间件`：记录请求数据（如访问频率）  
        ⇥ `限流中间件`：控制并发请求量

---

​**​逻辑总结​**​

1. ​**​认证流程​**​  
    `客户端请求Token` → `服务端生成Token` → `客户端携带Token访问` → `服务端校验Token`
2. ​**​安全控制​**​  
    通过三个中间件实现：  
    ✅ 身份认证（JWT验证）  
    ✅ 行为监控（统计）  
    ✅ 资源保护（限流）




---

### 11.1 实现oauth

颁发token的逻辑

开发一个路由注册器`/oauth/tokens` 用于实现租户tokens 的验证和管理

利用postman等工具发送请求，或者使用curl的语法：

```bash
curl 'http://app_id_b:8d7b11ec9be0e59a36b52f32366c09cb@127.0.0.1:8891/oauth/tokens' -d 'grant_type=client_credentials&scope=read_write'
```



```json
{
    "errno": 0,
    "errmsg": "",
    "data": {
        "access_token": "",
        "expires_in": "",
        "token_type": "",
        "scope": ""
    },
    "trace_id": "",
    "stack": null
}
```


分析postman等工具封装的请求：
其中header的authorization字段，使用了basic64编码

```bash
curl --location --request POST 'http://127.0.0.1:8891/oauth/tokens' \
--header 'User-Agent: Apifox/1.0.0 (https://apifox.com)' \
--header 'Authorization: Basic YXBwX2lkXzM6OGQ3YjExZWM5YmUwZTU5YTM2YjUyZjMyMzY2YzA5Y2I=' \
--header 'Accept: */*' \
--header 'Host: 127.0.0.1:8891' \
--header 'Connection: keep-alive' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'grant_type=client_credentials' \
--data-urlencode 'scope=read_write'
```

---


### 11.2 鉴权中间件

要注意的是，鉴权中间件是必须要打开“权限验证”的选项才可以

将oauth颁发的token放置在header里面，在中间件中实现鉴权，
如果没有token，则拦截请求

注：这里又遇到了内存slice的问题，经过前端界面提交的更改，在重启代理服务器前，仍然会无效
> 解决这个问题，是不是应该设计，如果缓存里没有，则从数据库查找？（或者应该使用redis的订阅）

![[Pasted image 20250802225017.png]]

在客户端中，可以设置一个协程，实现自动刷新token
从而实现安全的凭证管理



---


### 11.3 租户流量统计





在dao/app.go中实现了租户的流量统计

实现效果是使用压测工具进行请求（这一步要附带租户的token在header里面，否则会报错not match valid app），租户管理页面的qps会实时（点击搜索）更新

命令如下：
这里的token由于比较长，粘贴到终端的时候极易出错

```bash
wrk -t5 -c20 -d30s --latency -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTQyMTI2NzUsImlzcyI6ImxpbmRlbl90ZXN0Ml84M18xIn0.4-ovo4n7-VIkLvnC3PufjmfmfE4clj1BhNApqY_zWk4" "http://127.0.0.1:8891/test/ahttp/hello"
```


```bash
curl -i -X GET -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTQyMTI2NzUsImlzcyI6ImxpbmRlbl90ZXN0Ml84M18xIn0.4-ovo4n7-VIkLvnC3PufjmfmfE4clj1BhNApqY_zWk4"  "http://127.0.0.1:8891/test/ahttp/hello"
```


```bash
ab -n1000 -c20 -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTQyMTI2NzUsImlzcyI6ImxpbmRlbl90ZXN0Ml84M18xIn0.4-ovo4n7-VIkLvnC3PufjmfmfE4clj1BhNApqY_zWk4" "http://127.0.0.1:8891/test/ahttp/abcd"
```

+ 如果没有token，则要使用用户密钥，去`/oauth/token`先请求token
+ 注意这里测试的租户限流规则，优先级低于服务端限流和客户端限流，所以请求的服务要先保证这两个规则不影响实验结果。


注意：日请求量（qpd）的限流，也写在了flow_count中



### 11.4 租户限流：qps


这里要注意的是appInfo缓存在内存里，每次调整了app的qps限流，必须重启服务器（后续更改成redis的订阅机制）

另外还要注意，即使限流中间件有效工作，也有一定的概率在租户管理中显示异常（但是显示异常不会差太多，一般是比 qps限制\*3 多一点

因为qps的原理是计算在一定时间间隔内的请求数量，除以时间间隔





---


## 第十二章 TCP代理服务(demo)


### 12.1 概述


![[Pasted image 20250803201102.png]]


TCP层的数据包（单位：字节）：
其中，应用比如是HTTP等
![[Pasted image 20250803201355.png]]


四层负载均衡(路由转发)：

![[Pasted image 20250803201523.png]]


七层负载均衡(反向代理）：

![[Pasted image 20250803201632.png]]

|​**​对比维度​**​|​**​路由转发 (如NAT)​**​|​**​反向代理 (如Nginx)​**​|​**​技术影响​**​|
|---|---|---|---|
|​**​连接建立次数​**​|客户端与服务器​**​仅1次​**​TCP握手|客户端→代理 + 代理→服务器 → ​**​共2次​**​握手|代理增加连接开销，延迟更高|
|​**​运行层级​**​|​**​内核层​**​ (操作系统网络栈)|​**​用户层​**​ (独立应用程序)|内核层转发效率更高，代理灵活性更强|
|​**​数据处理位置​**​|内核协议栈直接处理，​**​不经过Buffer​**​|数据需复制到​**​程序Buffer​**​再转发|代理的Buffer复制增加CPU/内存开销|


如何进行TCP代理？
+ 本质上还是**7层反向代理**，只是代理的内容是TCP协议包
	+ 初始化tcp服务器
	+ 创建上游连接(socket)
	+ 创建下游连接(socket)
+ 因为4层的代理比较复杂，涉及到内核层。虽然开发效率更高，但是难度远超7层（应用层）


---




### 12.2 TCP响应服务器开发

+ 参照`http.util.ReverseProxy`，实现服务与代理的逻辑分离
	+ 构建一个TCP服务器（封装接口在handler内）
		+ 监听服务
		+ 获取构建新连接对象，设置超时时间与keepalive
		+ 设置方法退出时连接关闭
		+ 调用回调接口`TcpHandler`
	+ 构建一个TCP代理
	+ 将上面两个元素结合，通过负载均衡结合在一起


这里注意到了一个点：类型断言和类型转换的区别

全部集成在了`Go_MSA_gateway/tests/tcp_real_server/tcp_real_server_register.go`里面


```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ telnet 127.0.0.1 3003
Trying 127.0.0.1...
Connected to 127.0.0.1.
Escape character is '^]'.
tcpHandler
Connection closed by foreign host.
```

后面继续使用该服务器，作为代理的服务

注意的是，目前这个服务器没有基于zookeeper实现服务发现


---


### 12.3 实现TCP反向代理 (七层代理，应用层)

+ 代理实现TcpHandler回调方法结构
+ 连接下游服务
- 设置退出时关闭连接
- 一边读数据一边写数据


核心步骤有以下两个：

1. 设置tcp连接

```go
// 设置dst的keepAlive参数（在数据复制前）
if ka := dp.keepAlivePeriod(); ka > 0 {
    if c, ok := dst.(*net.TCPConn); ok { // 确认是TCP连接
        c.SetKeepAlive(true)          // 启用Keepalive
        c.SetKeepAlivePeriod(ka)      // 设置探测间隔
    }
}
```


2. 设置tcp的代理(数据双向拷贝)

```go
errc := make(chan error, 1)  // 错误通道（缓冲为1）

// 并发执行两个方向的数据复制
go dp.proxyCopy(errc, src, dst) // 客户端 → 后端服务器
go dp.proxyCopy(errc, dst, src) // 后端服务器 → 客户端
```

- 两个 `proxyCopy`协程​**​完全独立​**​，互不阻塞
- 通过带缓冲的 `errc`通道收集错误（避免协程泄漏）

```go
func (dp *TcpReverseProxy) proxyCopy(errc chan<- error, dst, src net.Conn) {
    _, err := io.Copy(dst, src)  // 核心复制逻辑
    errc <- err                  // 发送错误结果
}
```

如果errc收集到错误，那么另一方的通道也会关闭




### 12.4 `TCP`代理对多种协议进行测试


多种服务可以被代理，用于实现tcp代理的测试：

- 代理测试thrift : **推荐**
- 代理测试redis : **推荐**
- 代理测试websocket **不推荐**
- 代理测试http/https **不推荐**

总结TCP代理的特点：

- **流式**数据(例如二进制流）及**无状态数据**（没有header头等复杂信息）推荐使用
- 对服务管控控制比较少，只能做**流量控制**及**请求来源限制**
- 如果有对应协议代理推荐使用对应协议代理


---
 
<1> thwift的代理




安装完成后，检测thrift的安装是否成功

```bash
thrift -version
```


- Facebook的一个开源项目，后来进入Apache进行孵化
- Thrift也是支持跨语言的，所以它有自己的一套IDL
- Thrift的网络协议建立在TCP协议基础上
- 目前主要功能是支持 rpc 方法调用



这个仓库年代过于久远，就先不进行测试了，直接对redis进行测试
后面可以自己做一个tcp的代理服务，理论上所有直接基于tcp协议的服务都可以

例如mysql，



<2> redis的代理



直接将前面的TCP代理服务迁移到6379端口上，可以进行测试

```bash
$ telnet 127.0.0.1 2002
Trying 127.0.0.1...
Connected to localhost.
Escape character is '^]'.
set abc 123 
+OK
get abc
$3
123
```

上面先使用set，写入了键值对\[abc ： 123]

然后用get，获取了键值对的值


---

<3> tcp代理http服务器




```go
//http服务器测试：
//缺点对请求的管控不足，比如我们用来做baidu代理，因为无法更改请求host,所以很轻易把我们拒绝
rb := load_balance.LoadBanlanceFactory(load_balance.LbWeightRoundRobin)
rb.Add("127.0.0.1:2003", "40")
//rb.Add("www.baidu.com:80", "40")

proxy := proxy.NewTcpLoadBalanceReverseProxy(&tcp_middleware.
TcpSliceRouterContext{}, rb)
tcpServ := tcp_proxy.TcpServer{Addr: addr, Handler: proxy}
fmt.Println("tcp_proxy start at:" + addr)
tcpServ.ListenAndServe()
```

结论是，使用tcp的代理场景都是比较简单的代理场景，因为tcp的代理无法实现权限控制、header和host等信息的修改，只能传输最简单的二进制流




---









### 12.5 TCP代理中间件开发


实现思路：

1. 方法调用
2. 构建方法请求逻辑
3. 封装TCPHandler接口与TcpServer整合

![[Pasted image 20250803232254.png|666]]

+ 使用group来定义`/` ，自己设置路由器(包括use等一套方法全部自己实现)
+ 后续基于方法链，实现中间件的洋葱模型


![[Pasted image 20250803232340.png|777]]




ip白名单的中间件：

```go
package tcp_middleware

import "strings"

func IpWhiteListMiddleware() func(c *TcpSliceRouterContext) {
    return func(c *TcpSliceRouterContext) {
        remoteAddr := c.conn.RemoteAddr().String()
        if strings.HasPrefix(remoteAddr, "127.0.0.1") {
            c.Next()
        } else {
            c.Abort()
            c.conn.Write([]byte("ip_whitelist auth invalid"))
            c.conn.Close()
        }
    }
}
```






## 第十三章 `TCP`代理服务实战开发


章节标题：
+ 13-1 TCP代理服务器实战开发概述
+ 13-2 TCP代理服务器开发
+ 13-3 TCP中间件开发
+ 13-4 TCP中间件设置
+ 13-5 压力测试




![[Pasted image 20250803233157.png|666]]


![[Pasted image 20250803233246.png|666]]




---





### 13.1 TCP反向代理服务器开发


<1> 正确开发与结果



得到的正确结果：

```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ telnet 127.0.0.1 8011
Trying 127.0.0.1...
Connected to 127.0.0.1.
Escape character is '^]'.
tcpHandler
Connection closed by foreign host.
```


---


<2> 优雅退出的问题

这里找到了到优雅退出有问题，下面是理论上的效果

代码：
```go
if err := tcpServer.ListenAndServe(); err != nil && err != tcp_server.ErrServerClosed {
    log.Fatalf(format: "[INFO] tcp_proxy_run %v error:%v\n", addr, err)
}
```

详细说明：
1. **条件判断**：
   ```go
   if err := tcpServer.ListenAndServe(); err != nil && err != tcp_server.ErrServerClosed {
   ```
   - 调用 `tcpServer.ListenAndServe()` 方法，启动 TCP 服务器并监听请求。
   - 将返回的错误存储在变量 `err` 中。
   - 判断 `err` 是否为非空（`err != nil`），并且错误不是 `tcp_server.ErrServerClosed`。

2. **日志输出**：
   ```go
   log.Fatalf(format: "[INFO] tcp_proxy_run %v error:%v\n", addr, err)
   ```
   - 如果条件成立（即服务器启动失败且错误不是 `ErrServerClosed`），调用 `log.Fatalf` 输出错误信息并终止程序。
   - 日志格式为：`[INFO] tcp_proxy_run %v error:%v\n`，其中 `%v` 分别替换为 `addr` 和 `err` 的值。





---


### 13.2 TCP反向代理中间件


复制ip_whitelist_middleware中间件和tcp_slice_router中间件


开发四个中间件：






<3> 启动tcp_real_server



<4>实现的效果

```bash
cyan@cyan-debian-server:~/Go_Projects/Go_MSA_gateway$ telnet 127.0.0.1 8011
Trying 127.0.0.1...
Connected to 127.0.0.1.
Escape character is '^]'.
tcpHandler
Connection closed by foreign host.
```


测试qps，可以使用分号连接句子，增加并发量：
```bash
telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011 ; telnet 127.0.0.1 8011
```


触发客户端限流：

```bash
Connected to 127.0.0.1.
Escape character is '^]'.
client flow limite : 2 ; client ip : 127.0.0.1:39062 ; service name :test_tcp_84_1Connection closed by foreign host.
```

触发白名单验证：

```bash
Trying 127.0.0.1...
Connected to 127.0.0.1.
Escape character is '^]'.
ClientIp:127.0.0.1:44484 not in white ip listConnection closed by foreign host.
```


另外要注意 的是，这一节的开发过程中，发现`tcp.vue`文件的表单数据有问题，**后面的grpc.vue也需要修改**







### 13.3 压力测试


这里使用了thrift组件进行压力测试，后面自己设计一个基于gotest的tcp测试（可以用测试redis为例）


**压测机器配置**
- **型号**: MacBook Pro
- **处理器**: 2.8 GHz Intel Core i5
- **内存**: 8 GB 1600 MHz DDR3

**压测对象及条件**

| 压测对象         | 压测条件                          | QPS     |
|------------------|-----------------------------------|---------|
| 纯 thrift 服务器  | 协程数 20，总请求时间：20 秒      | 30,000  |
| go_gateway 代理   | 协程数 20，总请求时间：20 秒      | 18,000  |

**总结**
- 在相同的压测条件下（协程数 20，总请求时间 20 秒），纯 `thrift` 服务器的 QPS（每秒查询量）为 **30,000**。
- 使用 `go_gateway` 代理时，QPS 降低至 **18,000**。



---



## 第十四章 `Grpc`透明代理开发

- grpc 基本知识科普
- grpc 实现透明代理难点
- grpc 代理原理及实现
- grpc 代理拓展负载均衡及拦截器




### 14.1 `Grpc`开发概述


- **grpc 介绍**
	- **gRPC 是 Google 出品的一个高性能、开源和通用的 RPC 框架**
	- **gRPC 基于 HTTP/2 标准设计**
	- **gRPC 支持普通 RPC，也支持双向流式传递**
	- **相对于 Thrift，连接可以多路复用，可传递 header 头数据**
- **grpc 安装**：https://github.com/grpc/grpc-go
- **grpc 抓包分析**
- **构建 grpc 测试服务端与客户端**
- **构建 grpc-gateway 测试服务端让服务器支持 http**







![[Pasted image 20250804153908.png|777]]

具体流程：
+ TCP三次握手
+ GRPC的post请求：编码方式为protobuf
+ GRPC的返回请求
+ TCP四次挥手

![[Pasted image 20250804154312.png|777]]
仔细看这里的Stream内的数据就是二进制流

抓包流程：
注意grpc也可以使用https

![[Pasted image 20250804154429.png]]

- **连接前，都会发送连接前言**
- **传输数据时，会涉及滑动窗口**
- **基于 HEADERS 帧进行传播和设置**
- **gRPC Data 内容基于 protobuf** ：这意味着必须使用IDL



### 14.2 `Grpc`安装和构建测试环境



<1> 安装命令

```bash
export GO111MODULE=on #启用 Go Modules 模式。
export GOPROXY=https://goproxy.io #配置 Go Modules 的代理服务器，恢复的话使用：unset GOPROXY
go get -u google.golang.org/grpc #安装并更新 gRPC 库
go get -u github.com/golang/protobuf/proto #安装 Protocol Buffers 的 Go 语言实现。
# 注：上面的这个仓库已经弃用（2025年），可以使用命令安装更新的protobuf:go get -u google.golang.org/protobuf/proto
go get -u github.com/golang/protobuf/protoc-gen-go #安装 Protocol Buffers 的 Go 语言生成器插件。
# 同样的原因，使用更新的命令：go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```



附更新版本的protubuf(google.golang.org/protobuf)的使用方法

```bash
protoc -I . --go_out=. --go_opt=paths=source_relative ./echo.proto
```

编译`echo.proto`文件，生成go代码


<2> 构建server与client

基于pb.go文件，可以实现接口，注册到rpc里面


服务端`server`代码：
```go
func (s *server) UnaryEcho(ctx context.Context, in *pb.EchoRequest) (*pb.EchoResponse, error) {
    fmt.Printf("— UnaryEcho —\n") //远程调用
    fmt.Printf("request received: %v, sending echo\n", in)
    return &pb.EchoResponse{Message: in.Message}, nil
}

func main() {
    flag.Parse()
    // 基于tcp
    lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    fmt.Printf("server listening at %v\n", lis.Addr())
    s := grpc.NewServer()
    //注册到服务器中
    pb.RegisterEchoServer(s, &server{})
    s.Serve(lis)
}

```

客户端`client`代码：

```go
func unaryCallWithMetadata(c pb.EchoClient, message string) {
    fmt.Printf("— unary —\n")

    // Create metadata and context.
    md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
    md.Append("authorization", "Bearer some-secret-token")

    ctx := metadata.NewOutgoingContext(context.Background(), md)
    r, err := c.UnaryEcho(ctx, &pb.EchoRequest{Message: message})
    if err != nil {
        ...
    }
    fmt.Printf("response:%v\n", r.Message)
}

```



















































































































































































































































































































end