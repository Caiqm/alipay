package alipay

// SecurityRiskComplaintInfo 消费者投诉详情信息
type SecurityRiskComplaintInfo struct {
	Id                     int64                            `json:"id"`                        // 投诉主表主键id，查询详情时使用本id进行查询
	OppositePid            string                           `json:"opposite_pid"`              // 被投诉人pid
	OppositeName           string                           `json:"opposite_name"`             // 投诉单中被投诉方的名称
	ComplainAmount         string                           `json:"complain_amount"`           // 投诉单涉及交易总金额（单位：人民币元）
	Contact                string                           `json:"contact"`                   // 联系方式
	GmtComplain            string                           `json:"gmt_complain"`              // 投诉时间
	GmtProcess             string                           `json:"gmt_process"`               // 处理时间
	GmtOverdue             string                           `json:"gmt_overdue"`               // 过期时间
	ComplainContent        string                           `json:"complain_content"`          // 用户投诉内容
	TradeNo                string                           `json:"trade_no"`                  // 投诉交易单号
	Status                 string                           `json:"status"`                    // 投诉状态：DROP_COMPLAIN 用户撤诉；DROP_OVERDUE_COMPLAIN 超时后用户撤诉；DROP_OVERDUE_PROCESSED 超时处理完成用户撤诉；WAIT_PROCESS 待处理；PROCESSING 处理中；OVERDUE 超时未处理；PROCESSED 已处理/已退款；REFUNDING 退款处理中
	StatusDescription      string                           `json:"status_description"`        // 投诉单状态枚举值描述
	ProcessCode            string                           `json:"process_code"`              // 商家处理投诉结果码
	ProcessMessage         string                           `json:"process_message"`           // 商家处理结果码对应描述
	ProcessRemark          string                           `json:"process_remark"`            // 商家处理备注
	ProcessImgUrlList      []string                         `json:"process_img_url_list"`      // 商家处理备注图片url列表
	GmtRiskFinishTime      string                           `json:"gmt_risk_finish_time"`      // 推送时间
	ComplaintTradeInfoList []SecurityRiskComplaintTradeInfo `json:"complaint_trade_info_list"` // 涉及的交易信息
	TaskId                 string                           `json:"task_id"`                   // 投诉单号id
	ComplainUrl            string                           `json:"complain_url"`              // 投诉网址
	CertifyInfo            []string                         `json:"certify_info"`              // 投诉凭证图片信息【注意事项】仅对定向商户开放
}

// SecurityRiskComplaintTradeInfo 投诉单涉及的交易信息
type SecurityRiskComplaintTradeInfo struct {
	Id                int64  `json:"id"`                  // 交易信息表主键id
	ComplaintRecordId int64  `json:"complaint_record_id"` // 投诉主表id
	TradeNo           string `json:"trade_no"`            // 支付宝交易单号
	OutNo             string `json:"out_no"`              // 商家订单号
	GmtTrade          string `json:"gmt_trade"`           // 交易时间
	GmtRefund         string `json:"gmt_refund"`          // 退款时间
	Status            string `json:"status"`              // 交易投诉状态：DROP_COMPLAIN 用户撤诉；OVERDUE 超时未处理；PROCESSED 已退款；REFUNDING 退款处理中；WAIT_PROCESS 待处理
	StatusDescription string `json:"status_description"`  // 交易投诉状态描述
	Amount            string `json:"amount"`              // 交易单金额（单位：人民币元）
}

// SecurityRiskComplaintInfoBatchQuery 查询消费者投诉列表接口请求参数 https://opendocs.alipay.com/open/8ad1ac86_alipay.security.risk.complaint.info.batchquery
type SecurityRiskComplaintInfoBatchQuery struct {
	AuxParam
	AppAuthToken            string   `json:"-"`                                     // 可选
	CurrentPageNum          int64    `json:"current_page_num,omitempty"`            // 可选 分页查询页码，不传默认为1，取值需大于0
	PageSize                int64    `json:"page_size,omitempty"`                   // 可选 每页条数，不传默认为10，取值需大于0
	GmtComplaintStart       string   `json:"gmt_complaint_start,omitempty"`         // 可选 按投诉时间范围查询，开始时间，格式：yyyy-MM-dd HH:mm:ss
	GmtComplaintEnd         string   `json:"gmt_complaint_end,omitempty"`           // 可选 按投诉时间范围查询，结束时间，格式：yyyy-MM-dd HH:mm:ss
	TradeNo                 string   `json:"trade_no,omitempty"`                    // 可选 支付宝交易单号
	StatusList              []string `json:"status_list,omitempty"`                 // 可选 投诉状态列表，如 DROP_COMPLAIN、OVERDUE、WAIT_PROCESS
	GmtProcessStart         string   `json:"gmt_process_start,omitempty"`           // 可选 按处理时间范围查询，开始时间，格式：yyyy-MM-dd HH:mm:ss
	GmtProcessEnd           string   `json:"gmt_process_end,omitempty"`             // 可选 按处理时间范围查询，结束时间，格式：yyyy-MM-dd HH:mm:ss
	TaskId                  string   `json:"task_id,omitempty"`                     // 可选 投诉单号
	TaskIdList              []string `json:"task_id_list,omitempty"`                // 可选 投诉单号列表
	Upgrade                 *bool    `json:"upgrade,omitempty"`                     // 可选 是否筛选升级投诉任务（消费者二次投诉），传 true/false 生效，不传不筛选
	HighRiskTag             *bool    `json:"high_risk_tag,omitempty"`               // 可选 是否筛选高风险工单，传 true/false 生效，不传不筛选
	GmtCreateStart          string   `json:"gmt_create_start,omitempty"`            // 可选 投诉单创建时间范围查询，开始时间，格式：yyyy-MM-dd HH:mm:ss
	GmtCreateEnd            string   `json:"gmt_create_end,omitempty"`              // 可选 投诉单创建时间范围查询，结束时间，格式：yyyy-MM-dd HH:mm:ss
	GmtUpgradePushTimeStart string   `json:"gmt_upgrade_push_time_start,omitempty"` // 可选 升级投诉推送时间范围查询，开始时间，格式：yyyy-MM-dd HH:mm:ss
	GmtUpgradePushTimeEnd   string   `json:"gmt_upgrade_push_time_end,omitempty"`   // 可选 升级投诉推送时间范围查询，结束时间，格式：yyyy-MM-dd HH:mm:ss
}

func (s SecurityRiskComplaintInfoBatchQuery) APIName() string {
	return "alipay.security.risk.complaint.info.batchquery"
}

func (s SecurityRiskComplaintInfoBatchQuery) Params() map[string]string {
	var m = make(map[string]string)
	m["app_auth_token"] = s.AppAuthToken
	return m
}

// SecurityRiskComplaintInfoBatchQueryRsp 查询消费者投诉列表接口响应参数
type SecurityRiskComplaintInfoBatchQueryRsp struct {
	Error
	TotalSize     int64                       `json:"total_size"`     // 满足条件的数据总记录条数
	CurrentPage   int64                       `json:"current_page"`   // 分页查询时的当前页码
	PageSize      int64                       `json:"page_size"`      // 分页查询时每页查询的记录条数
	ComplaintList []SecurityRiskComplaintInfo `json:"complaint_list"` // 投诉详情信息列表
}

// SecurityRiskComplaintInfoQuery 查询消费者投诉详情接口请求参数 https://opendocs.alipay.com/open/271499b9_alipay.security.risk.complaint.info.query
type SecurityRiskComplaintInfoQuery struct {
	AuxParam
	AppAuthToken string `json:"-"`           // 可选
	ComplainId   string `json:"complain_id"` // 必选 投诉主表主键id（查询列表返回的 id，非 task_id）
}

func (s SecurityRiskComplaintInfoQuery) APIName() string {
	return "alipay.security.risk.complaint.info.query"
}

func (s SecurityRiskComplaintInfoQuery) Params() map[string]string {
	var m = make(map[string]string)
	m["app_auth_token"] = s.AppAuthToken
	return m
}

// SecurityRiskComplaintInfoQueryRsp 查询消费者投诉详情接口响应参数
type SecurityRiskComplaintInfoQueryRsp struct {
	Error
	SecurityRiskComplaintInfo
}

// SecurityRiskComplaintProcessFinish 处理消费者投诉接口请求参数 https://opendocs.alipay.com/open/da75e1ec_alipay.security.risk.complaint.process.finish
type SecurityRiskComplaintProcessFinish struct {
	AuxParam
	AppAuthToken string                                `json:"-"`                       // 可选
	IdList       []int64                               `json:"id_list"`                 // 必选 本次进行处理的投诉id列表（投诉主表主键id，非 task_id）
	ProcessCode  string                                `json:"process_code"`            // 必选 商家处理投诉结果码：CONSENSUS_WITH_CLIENT 已联系到用户，协商一致，无异议；RECTIFICATION_NO_REFUND 不涉及退款，已针对投诉内容进行整改；REFUND 已退款，用户无异议；SUBMIT_PROOF_NOT_CONTACTED 已提交证明材料/不认可举报的证明材料；OTHER_CHANNEL_REFUND 其他渠道已退款；ORTHER 其他（官方枚举拼写为 ORTHER）
	Remark       string                                `json:"remark,omitempty"`        // 可选 本次投诉处理的备注信息，最大1024字
	ImgFileList  []SecurityRiskComplaintProcessImgFile `json:"img_file_list,omitempty"` // 可选 投诉处理附加上传的图片文件列表，先调用图片上传接口获取 file_url、file_key
	ReplyContent string                                `json:"reply_content,omitempty"` // 可选 商家完结留言内容，最多100字
}

// SecurityRiskComplaintProcessImgFile 投诉处理附加上传的图片
type SecurityRiskComplaintProcessImgFile struct {
	ImgUrl    string `json:"img_url"`     // 调用投诉处理附件图片上传接口返回的 file_url
	ImgUrlKey string `json:"img_url_key"` // 调用投诉处理附件图片上传接口返回的 file_key
}

func (s SecurityRiskComplaintProcessFinish) APIName() string {
	return "alipay.security.risk.complaint.process.finish"
}

func (s SecurityRiskComplaintProcessFinish) Params() map[string]string {
	var m = make(map[string]string)
	m["app_auth_token"] = s.AppAuthToken
	return m
}

// SecurityRiskComplaintProcessFinishRsp 处理消费者投诉接口响应参数
type SecurityRiskComplaintProcessFinishRsp struct {
	Error
	ComplaintProcessSuccess bool `json:"complaint_process_success"` // 本次投诉处理是否成功，表示系统后台是否成功收到本次请求并完成处理流程
}

// SecurityRiskComplaintFileUpload 投诉处理附件图片上传接口请求参数 https://opendocs.alipay.com/open/20ea7441_alipay.security.risk.complaint.file.upload
// 上传文件通过 Client 的 WithFileInformation(name, path, fileType) 选项设置；接口仅支持 JPG、JPEG、PNG，单张不超过 5M。
type SecurityRiskComplaintFileUpload struct {
	AuxParam
	AppAuthToken string `json:"-"` // 可选
}

func (s SecurityRiskComplaintFileUpload) APIName() string {
	return "alipay.security.risk.complaint.file.upload"
}

func (s SecurityRiskComplaintFileUpload) Params() map[string]string {
	var m = make(map[string]string)
	m["app_auth_token"] = s.AppAuthToken
	return m
}

// SecurityRiskComplaintFileUploadRsp 投诉处理附件图片上传接口响应参数
type SecurityRiskComplaintFileUploadRsp struct {
	Error
	FileName string `json:"file_name"` // 本次上传的文件名
	FileKey  string `json:"file_key"`  // 本次上传的文件生成的key，处理投诉时作为 img_url_key 传入
	FileUrl  string `json:"file_url"`  // 本次上传的文件生成的url，处理投诉时作为 img_url 传入
}

// SecurityRiskComplaintReplySend 商户投诉留言接口请求参数 https://opendocs.alipay.com/open/a925dbf0_alipay.security.risk.complaint.reply.send
type SecurityRiskComplaintReplySend struct {
	AuxParam
	AppAuthToken string `json:"-"`                      // 可选
	ReplyContent string `json:"reply_content"`          // 必选 商户留言内容，长度1-2048
	ComplaintId  string `json:"complaint_id,omitempty"` // 投诉id（投诉主表主键），与 record_id 二选一，新接入建议使用 record_id
	RecordId     int64  `json:"record_id,omitempty"`    // 投诉记录主键ID（与 complaint_id 值一致），与 complaint_id 二选一
}

func (s SecurityRiskComplaintReplySend) APIName() string {
	return "alipay.security.risk.complaint.reply.send"
}

func (s SecurityRiskComplaintReplySend) Params() map[string]string {
	var m = make(map[string]string)
	m["app_auth_token"] = s.AppAuthToken
	return m
}

// SecurityRiskComplaintReplySendRsp 商户投诉留言接口响应参数（无业务响应参数）
type SecurityRiskComplaintReplySendRsp struct {
	Error
}

// SecurityRiskComplaintsMerchantsNotify 商户交易投诉通知接口（异步消息）https://opendocs.alipay.com/open/383a99fe_alipay.security.risk.complaints.merchants.notify
// 支付宝通过消息服务推送到应用网关，验签通过后解析 biz_content 即可；处理成功需返回纯文本 success。
type SecurityRiskComplaintsMerchantsNotify struct {
	ComplaintId  string `json:"complaint_id"`  // 该条消息所属的投诉记录主键ID
	MessageType  string `json:"message_type"`  // 消息类型：USER_REPLY 用户回复
	ReplyContent string `json:"reply_content"` // 用户在投诉记录下的回复内容
	ReplyTime    string `json:"reply_time"`    // 用户在投诉记录下的回复时间，格式：yyyy-MM-dd HH:mm:ss
}
