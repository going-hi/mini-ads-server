package ads

import (
	"log"
	"net"
	"net/http"
	"github.com/ferluci/fast-realip"
	"github.com/mssola/user_agent"
	"github.com/oschwald/geoip2-golang"
	"github.com/valyala/fasthttp"
)

type Server struct {
	geoip *geoip2.Reader
}

func NewServer(geoip *geoip2.Reader) *Server {
	return &Server{geoip: geoip}
}

func (s *Server) Listen() error {
	return fasthttp.ListenAndServe(":3001", s.handleHttp)
}


func (s *Server) handleHttp(ctx *fasthttp.RequestCtx) {
	ua := string(ctx.Request.Header.UserAgent())

	parsed := user_agent.New(ua)

	browserName, _ := parsed.Browser()

	ip := realip.FromRequest(ctx)

	country, err := s.geoip.Country(net.ParseIP(ip))

	if err != nil {
		log.Fatal(err.Error())
	}

	user := &User{
		Country: country.Country.IsoCode,
		Browser: browserName,
	}
	campaigns := GetStaticCampaigns()
	winner := MakeAuction(campaigns, user)

	if winner == nil {
		ctx.Redirect("https://example.com", http.StatusSeeOther)
		return
	}

	ctx.Redirect(winner.ClickUrl, http.StatusSeeOther)
}