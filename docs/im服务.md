# IM 服务

## 业务

- 消息发送对象：好友、群
- 消息情况[好友/群]
  - 在线发送、离线发送、历史记录获取
  - 在线用户查询、私聊推送、群聊推送和已读回执
  - 消息类型
- 消息特点
  - 时序性
  - 消息正文追加写入，已读状态单独更新
  - 分历史消息、在线消息、离线消息
- 聊天栏
  - 消息联系列表
  - 消息数量
  
### 分析

聊天消息按会话存储。打开聊天窗口需要查消息明细，打开首页则只需要知道有哪些会话和各自的最后一条消息。这里把数据拆成三个集合。

1. 聊天记录 chat_log
2. 会话摘要 conversation
3. 用户会话列表 conversations
   
#### 聊天记录存储设计

聊天记录包含有私聊、群聊，如果业务需求可能还有工作相关的通知信息，特点是新增频率高近期消息内容查询多，不存在修改，可删除就是撤回

- 方案1: 基于客户端缓存
  
在业界中，对用户消息的缓存大都会基于客户端缓存，将聊天记录存储在客户端中。

  - 优势：服务端无数据存储压力
  - 缺点：用户消息不同步，历史消息会因本地聊天记录而清空
  - 适合：比较不重要的消息交流、但不适合工作团队协作类型。

- 方案2：在方案1的基础上+服务端信息存储

聊天记录是具有时效性，往往更加关注前3个月内的消息，如果需要考虑到消息同步及跨机器的时候则在服务端中存储一份相应的消息记录，以用于跨应用的场景。

  - 方式：本地先缓存当前的消息，基于消息时序号记录消息的起始节点，在需要拉取历史消息时根据时序号分页拉取消息
  - 优点：解决跨机器切换账号后无法获取消息记录问题，同时也可以实现消息的已读未读功能
  - 缺点：服务器需要设置好相应的存储记录的方式
  - 适合：对消息具有记录要求的场景以办公类型为主的业务则适合

实际设计：在实际设计的适合，理论上两种情况都可能会发生，一开始以不需要存储聊天记录为主，但随业务发展可能会需要，因此可以在项目中通过配置调节设置。

#### 聊天记录存储引擎选择

存储引擎的选择主要集中在是选择mysql还是mongodb。

mysql：是关系型数据库，适合处理结构化的数据，有良好的事务处理能力，对数据聚合统计有较好的处理，但在处理大量数据时可能会受到性能瓶颈的限制，分库分表的处理会较为麻烦。
mongodb：是一种面向文档的NoSQL数据库，适合存储非结构化或半结构化的数据。在处理较大数据量的时候具有更好的可扩展性和高可用性。
选择聊天记录的存储方式应根据具体的业务需求和技术要求来进行评估和选择。如果需要复杂的查询和统计功能，且数据量较小，可以选择关系型数据库（如MySQL）；如果需要更灵活的查询和索引功能，且数据量较大，可以选择文档型数据库（如MongoDB）。

这里以mongodb作为数据的存储引擎。

主要考虑数据因为发展具有较多的情况。

#### 会话id

聊天记录的查询分为发起人和接收人即send_id与recv_id，针对好友之间的消息查询在实现的方案上采通常采用会话id来查询。

对会话id的设置可以有两种方案

- 方案1：基于sendId与recvId进行计算后生成一个特定的值作为id。

- 方案2：会话id采用自增，额外新增一个关联关系表。

两种方案的特点上方案1是通过计算确定聊天记录，会同比与方案2能够减少较多空间的开销以及数据查询的复杂度，方案2主要是应对业务在全球的扩展时，可能当前用户id位数不够用的情况。

这里采用方案1。私聊双方的用户 ID 按数值排序，用下划线拼接，群聊直接使用群 ID。保留用户 ID 中的 `0x` 和前导零，查找在线连接时使用的是完整字符串。

```go
// pkg/wuid/wuid.go
func CombineId(aid, bid string) string {
    ids := []string{aid, bid}
    sort.Slice(ids, func(i, j int) bool {
        a, _ := strconv.ParseUint(ids[i], 0, 64)
        b, _ := strconv.ParseUint(ids[j], 0, 64)
        return a < b
    })
    return fmt.Sprintf("%s_%s", ids[0], ids[1])
}
```

例如 A 给 B 发消息，B 再回复 A，两条记录的发送人、接收人会交换，查询时用的会话 ID 相同。

## 项目结构

- apps
    - im
        - immodels　MongoDB 的聊天记录、会话摘要、个人会话列表
        - rpc　建立会话、查询会话和聊天记录
        - ws
            - websocket　管理连接、读取消息、分发路由
            - ws　聊天消息、已读请求和推送结构
            - internal/handler　处理客户端请求和内部推送
    - task/mq
        - mqclient　向 Kafka 写入聊天消息和已读请求
        - internal/handler/msgTransfer　消费消息、保存记录、合并回执
    - social/rpc　提供当前用户的群列表和群成员
- pkg
    - wuid　生成用户 ID 和私聊会话 ID
    - bitmap　群聊已读位图
    - constants　聊天类型、消息类型和系统身份

## 前置准备

### 建表

MongoDB 使用 im 数据库。以 A 给 B 发送一条消息为例，先向 chat_log 插入一条记录，再用同一个 conversationId 更新 conversation。A、B 各自的 conversations 文档只保存个人会话信息。

| 集合 | 查询条件 | 保存内容 |
| --- | --- | --- |
| chat_log | conversationId、sendTime、_id | 消息正文、收发双方、已读记录 |
| conversation | conversationId | 消息总数 total 和最后一条消息 msg |
| conversations | userId | 以会话 ID 为键的 conversationList |

建议建立以下索引。已有数据先检查重复值，再建唯一索引。下面是建库示例，服务不会自动执行这些命令。

```javascript
use im
db.chat_log.createIndex({conversationId: 1, sendTime: -1, _id: -1})
db.chat_log.createIndex({chatType: 1, sendId: 1, conversationId: 1})
db.chat_log.createIndex({chatType: 1, recvId: 1, conversationId: 1})
db.conversation.createIndex({conversationId: 1}, {unique: true})
db.conversations.createIndex({userId: 1}, {unique: true})
```

聊天消息的 _id 由 Model 插入前生成。实时推送、查询消息和标记已读都使用同一个 ObjectID 的十六进制字符串。客户端发送时填写的帧 id 只用于关联请求。

### 构建服务

#### rpc

[im.proto](../apps/im/rpc/im.proto) 定义 IM 服务。修改消息字段后，在项目根目录重新生成消息类型。

```bash
protoc --go_out=apps/im/rpc apps/im/rpc/im.proto
```

```proto
// apps/im/rpc/im.proto
message GetChatLogReq {
  string conversationId = 1;
  int64 startSendTime = 2;
  int64 endSendTime = 3;
  int64 count = 4;
  string msgId = 5;
  string userId = 6;
  string cursorId = 7;
  bool offline = 8;
}

message GetChatLogResp {
  repeated ChatLog List = 1;
  bool hasMore = 2;
}

service Im {
  rpc GetChatLog(GetChatLogReq) returns (GetChatLogResp);
  rpc SetUpUserConversation(SetUpUserConversationReq) returns (SetUpUserConversationResp);
  rpc GetConversations(GetConversationReq) returns (GetConversationResp);
  rpc PutConversations(PutConversationReq) returns (PutConversationResp);
  rpc CreateGroupConversation(CreateGroupConversationReq) returns (CreateGroupConversationResp);
}
```

#### ws

客户端连接 `ws://127.0.0.1:10003/ws`，握手请求头带上 `Authorization: Bearer <登录返回的 token>`。认证通过后将连接和 uid 关联，后面的请求直接使用 conn.Uid。

[路由注册](../apps/im/ws/internal/handler/route.go) 中，业务帧的 frameType 为 1，服务端按 method 分发。

| method | 作用 |
| --- | --- |
| user.online | 查看在线用户及自己的连接身份 |
| conversation.list | 获取当前用户会话列表 |
| conversation.chat | 发送聊天消息、接收实时聊天推送 |
| conversation.history | 打开聊天窗口或向上翻页 |
| conversation.offline | 上线后从本地保存的位置向后补拉 |
| conversation.markread | 上报已读、接收回执 |
| push | Task MQ 内部推送，仅系统连接可用 |

#### mq

准备 MsgChatTransfer、MsgReadTransfer 两个 Kafka Topic。WS 是生产者，Task MQ 是消费者。消费完成后 Task MQ 再以 WebSocket 客户端身份向 WS 发送 push。

### 建立配置

#### rpc

```yaml
# apps/im/rpc/etc/im.yaml
Name: im.rpc
ListenOn: 127.0.0.1:10002
Etcd:
  Hosts: [127.0.0.1:2379]
  Key: im.rpc
SocialRpc:
  Etcd:
    Hosts: [127.0.0.1:2379]
    Key: social.rpc
Mongo:
  Url: "mongodb://<用户名>:<密码>@127.0.0.1:27017/?authSource=admin"
  Db: im
```

IM RPC 用 Social RPC 查询群成员及用户加入的群。Social API 创建群会话时调用 IM RPC，两个调用的方向和用途不同。群关系的写入过程见[社交服务](social.md)。

#### ws

```yaml
# apps/im/ws/etc/dev/im.yaml，以下为主要配置
ListenOn: 127.0.0.1:10003
JwtAuth:
  AccessSecret: "<与 User RPC 签发 Token 使用的密钥一致>"
ImRpc:
  Etcd:
    Hosts: [127.0.0.1:2379]
    Key: im.rpc
MsgChatTransfer:
  Topic: MsgChatTransfer
  Addrs: [127.0.0.1:9092]
MsgReadTransfer:
  Topic: MsgReadTransfer
  Addrs: [127.0.0.1:9092]
```

#### mq

```yaml
# apps/task/mq/etc/dev/task.yaml，以下为推送相关配置
Ws:
  Host: 127.0.0.1:10003
MsgReadHandler:
  GroupMsgReadHandler: 1
  GroupMsgReadRecordDelayTime: 60
  GroupMsgReadRecordDelayCount: 2
```

User RPC 启动时把系统 Token 写入 Redis 的 system:root:token。Task MQ 读取 Token 后连接 WS。两个服务需要使用同一个 Redis，IM RPC、WS 和 Task MQ 需要连接同一个 MongoDB 数据库。

基础设施就绪后，使用项目的 [start.sh](../deploy/script/start.sh) 按顺序启动业务进程。

```bash
./deploy/script/start.sh
```

## 业务实现

### 会话业务

#### rpc

- 建立会话

[SetUpUserConversation](../apps/im/rpc/internal/logic/setupuserconversationlogic.go) 根据聊天类型处理个人会话。私聊为双方分别补充条目，发起人默认显示，接收人在有新消息时显示。群聊需要先通过 GroupUsers 确认当前用户在群内。

```go
// apps/im/immodels/conversationsmodel.go
key := "conversationList." + c.ConversationId
_, err = m.conn.UpdateOne(ctx,
    bson.M{"userId": uid, key: bson.M{"$exists": false}},
    bson.M{"$set": bson.M{key: c}},
)
```

这里先保证个人文档存在，再只写缺失的会话。重复发送消息不会把已经保存的会话顺序和个人进度重置。

- 查询会话列表

[GetConversations](../apps/im/rpc/internal/logic/getconversationslogic.go) 先根据 userId 查 conversations，再补充历史私聊和当前加入的群，最后批量查询 conversation。

旧数据中可能只有 chat_log，没有个人会话条目。通过发送人、接收人查出相关的私聊 ID，可以继续拉取这些记录。缺少摘要时 msg 为空，旧消息数量也不会自动回填。

#### ws

```json
{
  "frameType": 1,
  "id": "list-1",
  "method": "conversation.list",
  "data": {}
}
```

[查询入口](../apps/im/ws/internal/handler/conversation/query.go) 从登录连接读取用户 ID。响应保留请求的 id 和 method，data.conversationList 是按会话 ID 索引的对象。私聊的 targetId 是对方用户 ID，群聊是群 ID。列表显示时可按 msg.sendTime 排序。total 表示会话消息总数，不能直接当作当前用户的未读条数。

### 聊天业务

#### ws

- 私聊

```json
{
  "frameType": 1,
  "id": "chat-1",
  "method": "conversation.chat",
  "data": {
    "chatType": 2,
    "resvId": "0x0000002000000001",
    "msg": {"mType": 0, "content": "明天几点开会？"}
  }
}
```

- 群聊

```json
{
  "frameType": 1,
  "id": "chat-2",
  "method": "conversation.chat",
  "data": {
    "chatType": 1,
    "resvId": "0x0000003000000001",
    "msg": {"mType": 0, "content": "明天上午十点开会"}
  }
}
```

这里的字段沿用原协议。聊天请求用 resvId，已读请求用 recvId。客户端只需要填写目标 ID，发送人由服务端从连接中取得。

```go
// apps/im/ws/internal/handler/conversation/conversation.go
switch data.ChatType {
case constants.SingleChatType:
    data.ConversationId = wuid.CombineId(conn.Uid, data.ResvId)
case constants.GroupChatType:
    data.ConversationId = data.ResvId
}
```

#### mq

[消息消费者](../apps/task/mq/internal/handler/msgTransfer/msgChatTransfer.go) 插入 chat_log，更新 conversation 的总数和最新消息。首次写入会话摘要使用 upsert。两步完成后调用 Transfer。

私聊把 recvId 交给 WS。群聊用群 ID 查询 GroupUsers，去掉原发送者，将成员用户 ID 放入 recvIds。WS 对每个接收者执行同一个 single 方法。

```go
// apps/im/ws/internal/handler/push/push.go
msg.Id = p.MsgId
msg.Method = "conversation.chat"
return srv.SendByUserId(msg, uid)
```

这里的 uid 是最终接收人。推送请求来自 Task MQ 的内部连接，不能直接将聊天正文写回该连接。接收方不在线时，消息仍然保存在 chat_log 中。

普通实时推送保留原来的 data.ConversationId、SenderId、ResvId、MType、Content 等字段，新增 data.msgId 和字符串形式的 data.sendTimeNs。客户端缓存时保存这两项，后续拉取可以按消息 ID 去重。

### 历史消息和离线消息

#### rpc

[GetChatLog](../apps/im/rpc/internal/logic/getchatloglogic.go) 使用当前用户 ID 和会话 ID 判断访问范围。私聊要求当前用户是会话的一方，群聊查询当前群成员。群聊按现有成员关系授权，没有按入群时间截断历史记录。

[Page](../apps/im/immodels/chatlogmodel.go) 使用 sendTime 和 _id 排序。例如两条消息时间相同，上一页只取到其中一条，下一页就继续比较 _id。查询时多取一条，用来判断 hasMore。

| 查询 | 起始位置 | 排序 | 可选结束时间 |
| --- | --- | --- | --- |
| history | 默认从最新开始，指定游标后取更早记录 | 倒序 | 大于 endSendTime |
| offline | 默认从最早开始，指定游标后取更新记录 | 正序 | 小于等于 endSendTime |

#### ws

- 打开聊天窗口，获取最近 20 条消息

```json
{
  "frameType": 1,
  "id": "history-1",
  "method": "conversation.history",
  "data": {
    "conversationId": "0x0000001000000001_0x0000002000000001",
    "count": 20
  }
}
```

响应中的 data.list 保存消息数组。下面是只有一条消息时的 data 示例。

```json
{
  "conversationId": "0x0000001000000001_0x0000002000000001",
  "list": [{
    "id": "678901234567890123456789",
    "conversationId": "0x0000001000000001_0x0000002000000001",
    "sendId": "0x0000001000000001",
    "recvId": "0x0000002000000001",
    "chatType": 2,
    "msgType": 0,
    "msgContent": "明天几点开会？",
    "sendTime": "1798535280826829980",
    "readRecords": null
  }],
  "hasMore": false,
  "next": {"startSendTime": "1798535280826829980", "cursorId": "678901234567890123456789"}
}
```

当 hasMore 为 true，保留原来的 method、conversationId 和 count，把 next 中的两个字段合并到下次请求的 data 中。空页没有 next。每次最多取 100 条，省略 count 或填写 0 时取 100 条。

- 重新上线后补拉

```json
{
  "frameType": 1,
  "id": "offline-1",
  "method": "conversation.offline",
  "data": {
    "conversationId": "0x0000001000000001_0x0000002000000001",
    "startSendTime": "1798535280826829980",
    "cursorId": "678901234567890123456789",
    "count": 20
  }
}
```

客户端按会话保存最近一条已同步消息的 sendTime 和 id。重新上线先查询会话列表，再对每个会话向后拉取。首次加载使用历史页的第一条作为最新位置，向上翻页使用最后一条，两个位置分开保存。

时间为 Unix 纳秒，查询时使用十进制字符串，避免 JavaScript 数字精度丢失。离线补拉按发送时间返回双方的增量消息，客户端在写入本地后推进游标。实时推送与补拉有重叠时按 id 去重。延迟落库的旧消息可以通过回拉一段历史补齐。

### 消息已读

#### ws

B 阅读 A 的私聊消息后，recvId 填 A 的用户 ID，msgIds 使用收到的消息 ID。群聊把 chatType 改为 1，conversationId 和 recvId 都填群 ID。

```json
{
  "frameType": 1,
  "id": "read-1",
  "method": "conversation.markread",
  "data": {
    "chatType": 2,
    "conversationId": "0x0000001000000001_0x0000002000000001",
    "recvId": "0x0000001000000001",
    "msgIds": ["678901234567890123456789"]
  }
}
```

每次提交 1 到 100 个消息 ID。WS 将登录用户作为读者，写入 MsgReadTransfer。收到业务回执表示对应消息的已读记录已更新，WebSocket 的 ACK 只处理帧确认。

#### mq

- 更新已读状态

[MsgReadTransfer](../apps/task/mq/internal/handler/msgTransfer/msgReadTransfer.go) 批量查询消息，核对消息所属会话、聊天类型、私聊收发双方或群成员。记录不存在、跨会话提交或数据库更新失败时返回错误，不推送该批结果。

私聊使用一个字节表示已读，群聊加载原来的位图并设置当前用户对应的位。更新时把旧位图放进查询条件，发生并发冲突就重新读取再合并。群位图通过哈希定位，存在碰撞的可能，不能用来精确统计已读人员名单。

- 合并群聊回执

[群回执任务](../apps/task/mq/internal/handler/msgTransfer/groupMsgRead.go) 按 conversationId 管理。GroupMsgReadHandler 为 0 时立即推送，为 1 时开启合并。私聊始终立即推送。

以 60 秒、2 次上报为例。

1. B 上报第一条已读，创建群任务并开始计时。
2. C 在第 10 秒上报，达到 2 次，立即提交这一批。两人读同一条消息时，保留包含两人状态的新位图。
3. 下一条上报使用新的批次。若 60 秒内没有第二次上报，到期发送。
4. 最后一批处理完后，连续两个等待周期没有新回执，删除该群任务并退出协程。

数量按成功处理的上报次数计算，一次请求可以携带多个消息 ID。等待中的批次保存在进程内，重启后可从聊天记录重新查询已读状态。

- 推送客户端

```json
{
  "frameType": 1,
  "method": "conversation.markread",
  "form_id": "0x0000002000000001",
  "data": {
    "conversationId": "0x0000001000000001_0x0000002000000001",
    "chatType": 2,
    "contentType": 1,
    "readRecords": {"678901234567890123456789": "AQ=="}
  }
}
```

readRecords 的键为消息 ID，值为 Base64 编码的已读记录。客户端按消息 ID 更新原消息。合并回执可能包含多个读者，form_id 留空，按群成员列表分发。
