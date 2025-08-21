package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/context"
	"golang.org/x/net/websocket"
)

func main() {
	port := flag.Int("port", 8092, "WebSocket监听端口")
	targetHost := flag.String("target-host", "1.94.239.41", "目标主机")
	targetPort := flag.Int("target-port", 8090, "目标端口")
	flag.Parse()

	targetAddr := fmt.Sprintf("%s:%d", *targetHost, *targetPort)

	http.Handle("/ws", websocket.Handler(func(ws *websocket.Conn) {
		handleConnection(ws, targetAddr)
	}))

	listenAddr := fmt.Sprintf(":%d", *port)

	log.Printf("🚀 WebSocket TCP代理启动 - 2025-08-21 08:51:22")
	log.Printf("👤 用户: skyrover001")
	log.Printf("📡 监听端口: %d", *port)
	log.Printf("🎯 代理目标: %s", targetAddr)

	log.Fatal(http.ListenAndServe(listenAddr, nil))
}

func handleConnection(ws *websocket.Conn, targetAddr string) {
	// 设置WebSocket为原始二进制模式
	ws.PayloadType = websocket.BinaryFrame

	// 连接目标TCP服务器
	tcpConn, err := net.DialTimeout("tcp", targetAddr, 10*time.Second)
	if err != nil {
		log.Printf("❌ 连接目标主机失败: %v", err)
		websocket.Message.Send(ws, fmt.Sprintf("连接失败: %v\r\n", err))
		return
	}
	defer tcpConn.Close()

	log.Printf("✅ 新连接代理到 %s - 2025-08-21 08:51:22", targetAddr)

	// 创建带超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	// 创建错误通道
	done := make(chan error, 2)

	// WebSocket -> TCP (处理用户输入)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("WebSocket->TCP panic: %v", r)
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				var data []byte
				err := websocket.Message.Receive(ws, &data)
				if err != nil {
					log.Printf("WebSocket接收错误: %v", err)
					done <- err
					return
				}
				
				if len(data) > 0 {
					// 处理换行符 - 保持原始格式，让TCP服务器处理
					processedData := processInputData(data)
					
					// 写入TCP连接
					n, err := tcpConn.Write(processedData)
					if err != nil {
						log.Printf("TCP写入错误: %v", err)
						done <- err
						return
					}
					
					log.Printf("📤 发送到TCP [%d字节]: %q", n, string(processedData))
				}
			}
		}
	}()

	// TCP -> WebSocket (处理服务器响应)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("TCP->WebSocket panic: %v", r)
			}
		}()

		buffer := make([]byte, 8192) // 增大缓冲区到8KB
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 设置读取超时
				tcpConn.SetReadDeadline(time.Now().Add(30 * time.Second))
				
				n, err := tcpConn.Read(buffer)
				if err != nil {
					if err != io.EOF {
						log.Printf("TCP读取错误: %v", err)
						done <- err
					}
					return
				}
				
				if n > 0 {
					// 直接发送原始数据到WebSocket，保持所有ANSI转义序列
					err := websocket.Message.Send(ws, buffer[:n])
					if err != nil {
						log.Printf("WebSocket发送错误: %v", err)
						done <- err
						return
					}
					
					// 简化日志输出，避免控制字符干扰
					cleanData := strings.ReplaceAll(string(buffer[:n]), "\x1b", "\\x1b")
					cleanData = strings.ReplaceAll(cleanData, "\r", "\\r")
					cleanData = strings.ReplaceAll(cleanData, "\n", "\\n")
					log.Printf("📥 从TCP接收 [%d字节]: %s", n, cleanData)
				}
			}
		}
	}()

	// 等待任一方向完成或超时
	select {
	case err := <-done:
		if err != nil && err != io.EOF {
			log.Printf("⚠️ 连接结束: %v", err)
		}
	case <-ctx.Done():
		log.Printf("⏰ 连接超时: %v", ctx.Err())
	}

	log.Printf("🔌 连接结束 - 2025-08-21 08:51:22")
}

// 处理输入数据，保持终端兼容性
func processInputData(data []byte) []byte {
	dataStr := string(data)
	
	// 只处理基本的换行符转换，其他保持原样
	dataStr = strings.ReplaceAll(dataStr, "\r\n", "\n")
	dataStr = strings.ReplaceAll(dataStr, "\r", "\n")
	
	return []byte(dataStr)
}