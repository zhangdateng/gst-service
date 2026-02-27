# Gusantong

这是一个基于Gin框架的Web应用程序模板。

## 功能特性

### 登录功能

项目已实现完整的用户登录功能，遵循router-controller-business-model-service架构：

- **Router层**：处理路由分发
- **Controller层**：处理HTTP请求参数
- **Business层**：实现业务逻辑
- **Model层**：实现数据库操作
- **Service层**：提供通用服务（如认证、加密等）

### 登录API

- **路径**：`POST /api/auth/login`
- **请求参数**：
  ```json
  {
    "username": "admin",
    "password": "123456"
  }
  ```
- **响应示例**：
  ```json
  {
    "code": 0,
    "msg": "success",
    "data": {
      "user_id": 1,
      "username": "admin",
      "token": "..."
    }
  }
  ```

### 默认用户

- 用户名：`admin`
- 密码：`123456`

### 蓬托斯脚手架
pontos-cli 依赖脚手架初始化项目

[蓬托斯](https://git.100tal.com/tal_content_arch_lib/pontos) 

[蓬托斯命令行](https://git.100tal.com/tal_content_arch_lib/pontos-cli)

### 目录说明
> 详细参考wiki：[pontos](https://wiki.zhiyinlou.com/pages/viewpage.action?pageId=177362962)

#### 简要说明
- config  `配置文件目录，环境依靠目录区分，默认配置文件名：app.toml`
  - development 
  - gray 
  - online 
  - test 
  - local `本地开发环境配置，git仓库忽略。`
  > 对于接入配置中心的项目， 配置文件可以直接删除。避免维护两处配置
- internal
  - application 
    - business `业务逻辑总目录，下面按照模块划分， 每个子目录下建议有interface.go定义该模块的接口`
    - wrapper(非必须) `各个business之间禁止相互调用。 如果在多个business层有共同代码时，为方便复用和防止循环引用，建议和business同级增加wrapper目录，其中增加对应的包，将business进行组合或者编排。`
    - constant `常量目录，尽可能的定义常量`
    - controller `只处理参数校验，具体实现都在business中处理`
    - errcode `定义本应用的错误码`
    - helper (非必须) `定义本应用的一些通用方法， 比如redis key的管理`
    - model `业务模型总目录，对应到各个表的CRUD，根据表的关联关系可聚合和拆分目录`
    - schema `定义本应用的数据表对应的结构体，也可拆分子目录`
    - proto `request、response等结构体`
    - service `一些下游依赖`
- pkg（非必须） 
- router `本应用所有的路由信息`
- script `执行各种构建、安装、分析等操作的脚本。`
- version `编译启动服务时，打印该服务的版本号等信息`