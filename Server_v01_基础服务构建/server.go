package main

import (
	"fmt"
	"net"
	"sync"
)

type Server struct {
	IP   string
	Port int
	//在线用户的列表
	OnlineMap map[string]*User
	mapLock   sync.RWMutex
	//消息广播的channel
	Message chan string
}

// 初始化Server的接口
func NewServer(ip string, port int) *Server {
	server := &Server{
		IP:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string)}
	return server

}

// 启动服务器的接口
func (this *Server) Start() {
	//socket listen监听
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.IP, this.Port))
	if err != nil {
		fmt.Println("无法监听，err:", err)
		return
	}
	//close 关闭
	defer listener.Close()
	//启动监听Message的goroutine
	go this.ListenMessage()
	for {
		//accept接收请求
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("无法接收，err:", err)
			continue
		}

		//do handle处理请求
		go this.Handler(conn)
	}
}

// 监听Message广播消息channel的goroutine
func (this *Server) ListenMessage() {
	for {
		msg := <-this.Message
		//将msg发送给在线的User
		this.mapLock.Lock()
		for _, cli := range this.OnlineMap {
			cli.C <- msg
		}
		this.mapLock.Unlock()
	}
}

// 广播消息的方法
func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg
	this.Message <- sendMsg
}

// 链接当前的业务
func (this *Server) Handler(conn net.Conn) {
	fmt.Println("链接建立成功")
	user := NewUser(conn)
	//用户上线，将用户加入到onlineMap中
	this.mapLock.Lock()
	this.OnlineMap[user.Name] = user
	//广播上线消息
	this.BroadCast(user, "已上线")
	//先阻塞一下这个
	select {}

}
