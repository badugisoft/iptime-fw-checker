package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

const (
	oidIPTimeModel           = ".1.3.6.1.4.1.12874.1.1.2.0"
	oidIPTimeFirmwareVersion = ".1.3.6.1.4.1.12874.1.1.3.0"
)

// SNMPConfig holds connection and authentication settings for querying an ipTIME router via SNMP.
type SNMPConfig struct {
	Host         string // Preferred target IP/hostname; falls back to BaseURL host if empty
	BaseURL      string
	Port         int
	Version      string // "2c" or "3" (auto-detected if empty)
	Community    string // SNMPv2c read-only community
	User         string // SNMPv3 USM username
	AuthProtocol string // "", "noauth", "md5", "sha", "sha224", "sha256", "sha384", "sha512"
	AuthPassword string
	PrivProtocol string // "", "nopriv", "des", "aes", "aes192", "aes256"
	PrivPassword string
	Timeout      time.Duration
}

// SNMPClient queries router model and current firmware version via SNMP v2c or v3.
type SNMPClient struct {
	baseURL      string
	target       string
	port         uint16
	version      string
	community    string
	user         string
	authProtocol gosnmp.SnmpV3AuthProtocol
	authPassword string
	privProtocol gosnmp.SnmpV3PrivProtocol
	privPassword string
	msgFlags     gosnmp.SnmpV3MsgFlags
	timeout      time.Duration
}

// NewSNMPClient validates SNMPConfig and constructs an SNMPClient.
func NewSNMPClient(cfg SNMPConfig) (*SNMPClient, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	hostSource := strings.TrimSpace(cfg.Host)
	if hostSource == "" {
		hostSource = baseURL
	}
	target, err := extractHost(hostSource)
	if err != nil {
		return nil, err
	}
	if baseURL == "" {
		baseURL = "http://" + target
	}

	port := cfg.Port
	if port <= 0 {
		port = 161
	}
	if port > 65535 {
		return nil, fmt.Errorf("유효하지 않은 SNMP 포트: %d", port)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	version, err := normalizeSNMPVersion(cfg.Version, cfg.User)
	if err != nil {
		return nil, err
	}

	client := &SNMPClient{
		baseURL: baseURL,
		target:  target,
		port:    uint16(port),
		version: version,
		timeout: timeout,
	}

	switch version {
	case "2c":
		community := strings.TrimSpace(cfg.Community)
		if community == "" {
			return nil, errors.New("SNMP v2c 사용 시 ROUTER_SNMP_COMMUNITY가 필요합니다")
		}
		client.community = community
	case "3":
		user := strings.TrimSpace(cfg.User)
		if user == "" {
			return nil, errors.New("SNMP v3 사용 시 ROUTER_SNMP_USER가 필요합니다")
		}
		authProto, err := parseAuthProtocol(cfg.AuthProtocol, cfg.AuthPassword)
		if err != nil {
			return nil, err
		}
		privProto, err := parsePrivProtocol(cfg.PrivProtocol, cfg.PrivPassword)
		if err != nil {
			return nil, err
		}
		if privProto != gosnmp.NoPriv && authProto == gosnmp.NoAuth {
			return nil, errors.New("SNMP v3 암호화(priv)를 사용하려면 인증(auth) 프로토콜과 비밀번호가 필요합니다")
		}
		if authProto != gosnmp.NoAuth && cfg.AuthPassword == "" {
			return nil, errors.New("SNMP v3 인증(auth) 사용 시 ROUTER_SNMP_AUTH_PASSWORD가 필요합니다")
		}
		if privProto != gosnmp.NoPriv && cfg.PrivPassword == "" {
			return nil, errors.New("SNMP v3 암호화(priv) 사용 시 ROUTER_SNMP_PRIV_PASSWORD가 필요합니다")
		}

		client.user = user
		client.authProtocol = authProto
		client.authPassword = cfg.AuthPassword
		client.privProtocol = privProto
		client.privPassword = cfg.PrivPassword
		client.msgFlags = resolveV3MsgFlags(authProto, privProto)
	}

	return client, nil
}

// BaseURL returns the normalized HTTP base URL of the router.
func (c *SNMPClient) BaseURL() string {
	return c.baseURL
}

// Version returns the normalized SNMP version ("2c" or "3").
func (c *SNMPClient) Version() string {
	return c.version
}

// Target returns the resolved SNMP host and port.
func (c *SNMPClient) Target() string {
	return fmt.Sprintf("%s:%d", c.target, c.port)
}

// FetchFirmwareInfo queries the ipTIME enterprise MIB for model name and current firmware version.
// LatestVersion is left empty so the server resolves it from the official download board.
func (c *SNMPClient) FetchFirmwareInfo(ctx context.Context) (FirmwareInfo, error) {
	snmp := c.buildGoSNMP(ctx)
	if err := snmp.Connect(); err != nil {
		return FirmwareInfo{}, fmt.Errorf("SNMP 연결 실패(%s): %w", c.Target(), err)
	}
	defer snmp.Conn.Close()

	pkt, err := snmp.Get([]string{oidIPTimeModel, oidIPTimeFirmwareVersion})
	if err != nil {
		return FirmwareInfo{}, fmt.Errorf("SNMP 조회 실패(%s): %w", c.Target(), err)
	}
	if pkt.Error != gosnmp.NoError {
		return FirmwareInfo{}, fmt.Errorf("SNMP 응답 오류(%s): %s", c.Target(), pkt.Error.String())
	}

	var rawModel, rawVersion string
	for _, pdu := range pkt.Variables {
		val, err := extractSNMPString(pdu)
		if err != nil {
			return FirmwareInfo{}, err
		}
		switch normalizeOID(pdu.Name) {
		case oidIPTimeModel:
			rawModel = val
		case oidIPTimeFirmwareVersion:
			rawVersion = val
		}
	}

	model := normalizeIPTimeModel(rawModel)
	if model == "" {
		return FirmwareInfo{}, errors.New("SNMP 응답에서 공유기 모델명을 찾을 수 없습니다")
	}
	version := normalizeIPTimeVersion(rawVersion)
	if version == "" {
		return FirmwareInfo{}, errors.New("SNMP 응답에서 현재 펌웨어 버전을 찾을 수 없습니다")
	}

	return FirmwareInfo{
		Model:          model,
		CurrentVersion: version,
		LatestVersion:  "",
	}, nil
}

func (c *SNMPClient) buildGoSNMP(ctx context.Context) *gosnmp.GoSNMP {
	params := &gosnmp.GoSNMP{
		Target:    c.target,
		Port:      c.port,
		Timeout:   c.timeout,
		Retries:   1,
		MaxOids:   gosnmp.MaxOids,
		Context:   ctx,
		Transport: "udp",
	}

	if c.version == "3" {
		params.Version = gosnmp.Version3
		params.SecurityModel = gosnmp.UserSecurityModel
		params.MsgFlags = c.msgFlags
		params.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 c.user,
			AuthenticationProtocol:   c.authProtocol,
			AuthenticationPassphrase: c.authPassword,
			PrivacyProtocol:          c.privProtocol,
			PrivacyPassphrase:        c.privPassword,
		}
	} else {
		params.Version = gosnmp.Version2c
		params.Community = c.community
	}

	return params
}

func extractHost(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("공유기 주소(ROUTER_URL)가 비어 있습니다")
	}

	candidate := raw
	if !strings.Contains(candidate, "://") {
		candidate = "http://" + candidate
	}
	u, err := url.Parse(candidate)
	if err != nil {
		return "", fmt.Errorf("공유기 주소 파싱 실패(%q): %w", raw, err)
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		// Fallback for bare host:port without scheme if url.Parse treated host as scheme.
		if h, _, splitErr := net.SplitHostPort(raw); splitErr == nil && h != "" {
			host = h
		}
	}
	if host == "" {
		return "", fmt.Errorf("공유기 주소에서 호스트를 추출할 수 없습니다(%q)", raw)
	}
	return host, nil
}

func normalizeSNMPVersion(raw, user string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "":
		if strings.TrimSpace(user) != "" {
			return "3", nil
		}
		return "2c", nil
	case "2", "2c", "v2c":
		return "2c", nil
	case "3", "v3":
		return "3", nil
	default:
		return "", fmt.Errorf("지원하지 않는 SNMP 버전(%q): 2c 또는 3만 지원합니다", raw)
	}
}

func parseAuthProtocol(raw, password string) (gosnmp.SnmpV3AuthProtocol, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		if password != "" {
			return gosnmp.SHA, nil
		}
		return gosnmp.NoAuth, nil
	case "noauth", "none":
		return gosnmp.NoAuth, nil
	case "md5":
		return gosnmp.MD5, nil
	case "sha", "sha1":
		return gosnmp.SHA, nil
	case "sha224":
		return gosnmp.SHA224, nil
	case "sha256":
		return gosnmp.SHA256, nil
	case "sha384":
		return gosnmp.SHA384, nil
	case "sha512":
		return gosnmp.SHA512, nil
	default:
		return gosnmp.NoAuth, fmt.Errorf("지원하지 않는 SNMPv3 인증 프로토콜(%q)", raw)
	}
}

func parsePrivProtocol(raw, password string) (gosnmp.SnmpV3PrivProtocol, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		if password != "" {
			return gosnmp.AES, nil
		}
		return gosnmp.NoPriv, nil
	case "nopriv", "none":
		return gosnmp.NoPriv, nil
	case "des":
		return gosnmp.DES, nil
	case "aes", "aes128":
		return gosnmp.AES, nil
	case "aes192":
		return gosnmp.AES192, nil
	case "aes256":
		return gosnmp.AES256, nil
	default:
		return gosnmp.NoPriv, fmt.Errorf("지원하지 않는 SNMPv3 암호화 프로토콜(%q)", raw)
	}
}

func resolveV3MsgFlags(auth gosnmp.SnmpV3AuthProtocol, priv gosnmp.SnmpV3PrivProtocol) gosnmp.SnmpV3MsgFlags {
	if auth == gosnmp.NoAuth {
		return gosnmp.NoAuthNoPriv
	}
	if priv == gosnmp.NoPriv {
		return gosnmp.AuthNoPriv
	}
	return gosnmp.AuthPriv
}

func extractSNMPString(pdu gosnmp.SnmpPDU) (string, error) {
	switch pdu.Type {
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.EndOfMibView:
		return "", fmt.Errorf("OID(%s)를 지원하지 않는 공유기입니다(%v)", pdu.Name, pdu.Type)
	}

	switch v := pdu.Value.(type) {
	case []byte:
		return strings.TrimSpace(string(v)), nil
	case string:
		return strings.TrimSpace(v), nil
	default:
		return "", fmt.Errorf("OID(%s) 응답 형식이 문자열이 아닙니다(%T)", pdu.Name, pdu.Value)
	}
}

func normalizeOID(oid string) string {
	oid = strings.TrimSpace(oid)
	if oid != "" && !strings.HasPrefix(oid, ".") {
		return "." + oid
	}
	return oid
}

// normalizeIPTimeModel strips the leading "ipTIME " brand prefix returned by SNMP
// (e.g. "ipTIME BE5100M" -> "BE5100M") to match the model format used by the scraper.
func normalizeIPTimeModel(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 6 && strings.EqualFold(s[:6], "iptime") {
		s = strings.TrimSpace(s[6:])
	}
	return strings.ToUpper(s)
}
