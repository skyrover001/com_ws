# 串口webshell

## 该项目实现了通过模拟串口通信，实现从webshell到远程主机登录的实验。项目的架构如下

### 项目架构

[webshell frontend]---websocket--->[webshell server]---tcp->[simulate com1]<------Serial port data stream------>[simulate com0]->[exec pty]

### 使用说明

1、linux 上安装socat 工具、golang环境、nginx

2、运行sim_com目录下的simu.sh，启动本地两个串口模拟串口通信

3、运行webshell server，在server目录下，go run main.go -port 9092 -target-host=localhost -target-port=8090 

4、配置webshell 前端页面访问，将web目录下的index.html放到/var/www/webshell目录下

5、配置nginx，将nginx目录下的webshell.conf 拷贝到/etc/nginx.conf.d/目录下，重加载nginx: nginx -s reload

6、访问nginx主机暴露的8092端口，点击登录即可
