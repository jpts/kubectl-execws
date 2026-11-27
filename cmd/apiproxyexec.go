package cmd

import (
	"errors"
	"fmt"
	"strings"
	"net/http"
	"net/url"

	"github.com/moby/term"
	"k8s.io/klog/v2"
)

func (c *cliSession) prepProxyExec() (*http.Request, error) {
	u, err := url.Parse(c.restConfig.Host)
	if err != nil {
		return nil, err
	}

	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return nil, errors.New("Cannot determine websocket scheme")
	}

	var ctrName string
	if c.opts.Container != "" {
		ctrName = c.opts.Container
	} else if len(c.opts.PodSpec.Containers) == 1 {
		ctrName = c.opts.PodSpec.Containers[0].Name
		klog.V(4).Infof("Discovered container name: %s", ctrName)
	} else {
		return nil, errors.New("Cannot determine container name")
	}

	// /api/v1/nodes/ip-192-168-79-173.eu-west-1.compute.internal:10250/proxy/exec/argo/httpbin-79f598f4cc-b87wr/main?command=id&output=1&error=1
	nodeName := c.opts.PodSpec.NodeName
	u.Path, err = url.JoinPath(u.Path, "api", "v1", "nodes", fmt.Sprintf("%s:10250", nodeName), "proxy", "exec", c.namespace, c.opts.Pod, ctrName)
	if err != nil {
		return nil, err
	}
	//u.Path = u.Path + fmt.Sprintf("/%s?command=id/", ctrName)

	query := url.Values{}
	query.Add("output", "1")
	query.Add("error", "1")

	for _, c := range c.opts.Command {
		query.Add("command", c)
	}

	if c.opts.TTY {
		stdIn, _, _ := term.StdStreams()
		_, c.RawMode = term.GetFdInfo(stdIn)
		if !c.RawMode {
			klog.V(2).Infof("Unable to use a TTY - input is not a terminal or the right kind of file")
		}
		query.Add("tty", "1")
	}

	if c.opts.Stdin {
		query.Add("input", "1")
	}
	u.RawQuery = query.Encode()

	req, err := http.NewRequest(http.MethodPost, u.String(), strings.NewReader(u.RawQuery))
	if err != nil {
		return nil, err
	}
	klog.V(7).Infof("Making request to kubelet API via proxy: %s", u.RequestURI())

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")


	return req, nil
}
