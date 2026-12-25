package example

type Client struct{}

func (c *Client) One()    {}
func (cl *Client) Two()   {}
func (*Client) Unnamed()  {}
func (_ *Client) Blank()  {}

func (client *Client) TooLong() {} // want `receiver name "client" is 6 characters \(max 2\)`
func (srv *Client) Three()      {} // want `receiver name "srv" is 3 characters \(max 2\)`
func (self *Client) Self()      {} // want `avoid generic receiver name "self"`
func (this *Client) This()      {} // want `avoid generic receiver name "this"`
func (me *Client) Me()          {} // want `avoid generic receiver name "me"`
