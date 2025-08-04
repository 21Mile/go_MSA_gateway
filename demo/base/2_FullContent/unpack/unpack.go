package unpack

import (
	"encoding/binary"
	"errors"
	"io"
)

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
