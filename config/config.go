package config

type Config struct {
	RabbitMQURI                string `default:"amqp://admin:admin@localhost:5672/"    help:"URI de conexão com o RabbitMQ."                                                                                        short:"q"`
	MongoURI                   string `default:"mongodb://admin:admin@localhost:27017" help:"URI de conexão com o MongoDB."                                                                                         short:"m"`
	Port                       int    `default:"80"                                    help:"Porta para ouvir."                                                                                                     short:"p"`
	Version                    string `default:"development build"                     help:"Definir versão do app."                                                                                                short:"v"`
	Name                       string `default:"Order Manager"                         help:"Definir nome do app."                                                                                                  short:"n"`
	GracefulShutdownTimeoutSec int    `default:"10"                                    help:"Definir tempo em segundos para que todas as goroutines finalizem de lidar com o request atual ao desligar o servidor." short:"t"`
	ReadTimeoutSec             int    `default:"15"                                    help:"Definir tempo em segundos para timeout de leitura do request."                                                         short:"r"`
	WriteTimeoutSec            int    `default:"15"                                    help:"Definir tempo em segundos para timeout de escrita do response."                                                        short:"w"`
	IdleTimeoutSec             int    `default:"60"                                    help:"Definir tempo em segundos para timeout de conexões ociosas."                                                           short:"i"`
	DBConnMaxLifetimeSec       int    `default:"0"                                     help:"Definir tempo em segundos para o máximo de vida útil de uma conexão com o banco de dados."`
	DBMaxIdleConns             int    `default:"50"                                    help:"Definir número máximo de conexões ociosas com o banco de dados."`
	DBMaxOpenConns             int    `default:"50"                                    help:"Definir número máximo de conexões abertas com o banco de dados."`
}
