package alipay

// SecurityRiskComplaintInfoBatchQuery 查询消费者投诉列表接口 https://opendocs.alipay.com/open/8ad1ac86_alipay.security.risk.complaint.info.batchquery
func (c *Client) SecurityRiskComplaintInfoBatchQuery(param SecurityRiskComplaintInfoBatchQuery) (result *SecurityRiskComplaintInfoBatchQueryRsp, err error) {
	err = c.doRequest("POST", param, &result)
	return result, err
}

// SecurityRiskComplaintInfoQuery 查询消费者投诉详情接口 https://opendocs.alipay.com/open/271499b9_alipay.security.risk.complaint.info.query
func (c *Client) SecurityRiskComplaintInfoQuery(param SecurityRiskComplaintInfoQuery) (result *SecurityRiskComplaintInfoQueryRsp, err error) {
	err = c.doRequest("POST", param, &result)
	return result, err
}

// SecurityRiskComplaintProcessFinish 处理消费者投诉接口 https://opendocs.alipay.com/open/da75e1ec_alipay.security.risk.complaint.process.finish
func (c *Client) SecurityRiskComplaintProcessFinish(param SecurityRiskComplaintProcessFinish) (result *SecurityRiskComplaintProcessFinishRsp, err error) {
	err = c.doRequest("POST", param, &result)
	return result, err
}

// SecurityRiskComplaintFileUpload 投诉处理附件图片上传接口 https://opendocs.alipay.com/open/20ea7441_alipay.security.risk.complaint.file.upload
// 上传文件通过 Client 的 WithFileInformation(name, path, fileType) 选项设置
func (c *Client) SecurityRiskComplaintFileUpload(param SecurityRiskComplaintFileUpload) (result *SecurityRiskComplaintFileUploadRsp, err error) {
	err = c.postFormData("POST", param, &result)
	return result, err
}

// SecurityRiskComplaintReplySend 商户投诉留言接口 https://opendocs.alipay.com/open/a925dbf0_alipay.security.risk.complaint.reply.send
func (c *Client) SecurityRiskComplaintReplySend(param SecurityRiskComplaintReplySend) (result *SecurityRiskComplaintReplySendRsp, err error) {
	err = c.doRequest("POST", param, &result)
	return result, err
}
