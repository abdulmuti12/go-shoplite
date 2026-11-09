<?php

use App\Http\Controllers\Admin\AdminController;
use App\Http\Controllers\Admin\AuthController;
use App\Http\Controllers\Admin\CategoryController;
use App\Http\Controllers\Admin\ProductController;
use App\Http\Controllers\Admin\PromotionController;
use App\Http\Controllers\Admin\PressReleaseController;
use App\Http\Controllers\Admin\ProjectController;
use App\Http\Controllers\Admin\CatalogController;
use App\Http\Controllers\Admin\BannerController;
use App\Http\Controllers\Admin\CustomerController;
use App\Http\Controllers\Admin\BrandController;
use App\Http\Controllers\Admin\LogoController;
use App\Http\Controllers\Admin\OrderController;
use App\Http\Controllers\Admin\ContactUsController;
use App\Http\Controllers\Admin\ListContactController;
use App\Http\Controllers\Admin\TransactionController;
use App\Http\Controllers\Admin\DashboardController;
use App\Http\Controllers\Admin\MadeController;
use App\Http\Controllers\Admin\RolesController;
use App\Http\Controllers\Customer\AuthCustomerController;
use App\Http\Controllers\Customer\CustomerDataController;
use App\Http\Controllers\Customer\CustomerOrderController;
use App\Http\Controllers\Customer\CustomerTransactionController;
use App\Http\Controllers\Customer\ProductCustomerController;
use App\Http\Controllers\Customer\OurProjectController;
use App\Http\Controllers\Customer\ProjectCustomerController;
use App\Http\Controllers\Customer\ContactUsCustomerController;
use App\Http\Controllers\Customer\EmailSubscriberController;
use App\Http\Controllers\Customer\HomeController;
use App\Http\Controllers\Customer\PartController;
use App\Http\Controllers\Customer\PressController;
use App\Http\Controllers\Customer\PromotionCustomersController;
use App\Http\Middleware\CanAccessMenu;
use App\Models\Admin;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::get('/check-route', fn() => 'ok');

Route::prefix('admins')->group(function () {
    Route::post('/login', [AuthController::class, 'login'])->middleware('throttle:8,1')->name('logincheck');
    Route::get('/check-route', fn() => 'ok')->name('login');
    Route::post('/forgot_password', [AuthController::class, 'sendResetLinkEmail'])->middleware('throttle:5,1');
    Route::post('/reset_password', [AuthController::class, 'reset'])->middleware('throttle:5,1');

    Route::get('active-logo', [LogoController::class, 'activeLogo'])->name('logo.active');


    Route::middleware(['jwt.auth'])->group(function () {
        Route::get('/me', [AuthController::class, 'me']);
        Route::post('/change-password', [AuthController::class, 'changePassword']);

        Route::apiResource('admin', AdminController::class);
        Route::apiResource('role', RolesController::class);
        route::get('get-role', [AdminController::class, 'getRole'])->name('getRole');
        route::get('get-role', [AdminController::class, 'getRole'])->name('getRole');
        route::get('get-menu', [RolesController::class, 'getMenu'])->name('getMenu');
        route::get('get-edit-role/{id}', [RolesController::class, 'edit'])->name('editRole');
        
        Route::post('/logout', [AuthController::class, 'logout']);
        Route::get('adminEdit/{id}', [AdminController::class, 'edit']);
        Route::apiResource('product', ProductController::class);
        Route::apiResource('promotion', PromotionController::class);
        Route::apiResource('press-release', PressReleaseController::class);
        Route::apiResource('project', ProjectController::class);
        Route::apiResource('catalog', CatalogController::class);
        Route::apiResource('banner', BannerController::class);
        route::get('banner-edit/{id}', [BannerController::class, 'edit'])->name('editBanner');
        Route::apiResource('contact-us', ContactUsController::class);
        Route::apiResource('list-contact',ListContactController::class);
        Route::apiResource('customer', CustomerController::class);
        Route::apiResource('order', OrderController::class);
        Route::apiResource('made', MadeController::class);
        route::get('made-edit/{id}', [MadeController::class, 'edit'])->name('editMade');

        Route::apiResource('transaction', TransactionController::class);
    
        Route::apiResource('brand', BrandController::class);
        route::get('brand-edit/{id}', [BrandController::class, 'edit'])->name('editBrand');

        Route::get('get-category', [ProductController::class, 'getCategory'])->name('getCategory');
        Route::get('get-brand', [ProductController::class, 'getBrand'])->name('getBrand');
        Route::get('edit-product/{id}', [ProductController::class, 'edit'])->name('edit');
        Route::get('get-material', [ProductController::class, 'getMaterial'])->name('getMaterial');

        Route::get('edit-promotion/{id}', [PromotionController::class, 'edit'])->name('editPromotion');
        Route::get('get-brand', [PromotionController::class, 'getBrand'])->name('getBrand');

        Route::get('edit-pressrelease/{id}', [PressReleaseController::class, 'edit'])->name('editpressRelease');
        Route::get('get-brand', [PressReleaseController::class, 'getBrand'])->name('getBrand');

        Route::get('edit-project/{id}', [ProjectController::class, 'edit'])->name('editProject');
        Route::get('get-brand', [ProjectController::class, 'getBrand'])->name('getBrand');
        Route::get('get-category', [ProjectController::class, 'getCategory'])->name('getCategory');

        Route::get('edit-catalog/{id}', [CatalogController::class, 'edit'])->name('editCatalog');
        Route::get('get-brand', [CatalogController::class, 'getBrand'])->name('getBrand');

        Route::get('dashboard', [DashboardController::class, 'data'])->name('data');

        Route::apiResource('category', CategoryController::class);

       Route::apiResource('logo', LogoController::class);
       Route::get('logo-edit/{id}', [LogoController::class, 'edit'])->name('editLogo');
       Route::patch('logo/{id}/set-active', [LogoController::class, 'setActive'])->name('logo.setActive');



        // Route::middleware([CanAccessMenu::class . ':Dashboard'])->get('/dashboard', function () {
        //     return response()->json(['message' => 'Welcome to Dashboard']);
        // });

        Route::middleware([CanAccessMenu::class . ':Users'])->get('/users', function () {
            return response()->json(['message' => 'Users Page']);
        });

        Route::middleware([CanAccessMenu::class . ':Settings'])->get('/settings', function () {
            return response()->json(['message' => 'Settings Page']);
        });
    });
});

Route::apiResource('product', ProductCustomerController::class);
Route::apiResource('project', ProjectCustomerController::class);
Route::apiResource('press', PressController::class);
Route::get('part-color', [PartController::class, 'getColor'])->name(name: 'color');
Route::get('press-release', [PressController::class, 'getPress'])->name(name: 'press-release');
Route::get('part-category', [PartController::class, 'getCategory'])->name(name: 'category');
Route::get('part-type-product', [PartController::class, 'getType'])->name(name: 'product-type');
Route::get('part-brand', [PartController::class, 'getBrand'])->name(name: 'brand');
Route::get('home-banner', [HomeController::class, 'getHomeBanner'])->name(name: 'brand');
Route::get('customer-promotion', [PromotionCustomersController::class, 'index'])->name(name: 'customer-promotion');


// Route::apiResource('project', OurProjectController::class,);
Route::apiResource('contact-us', ContactUsCustomerController::class);
Route::post('email-subscriber', [EmailSubscriberController::class,'store']);
Route::prefix('customers')->group(function () {
    Route::post('/register', [AuthCustomerController::class, 'register'])->middleware('throttle:10,1')->name('register-customer');
    Route::post('/social-register-auth', [AuthCustomerController::class, 'socialRegister'])->middleware('throttle:10,1')->name('social-register-auth');
    Route::post('/social-login', [AuthCustomerController::class, 'socialLogin'])->middleware('throttle:10,1')->name('social-login-customer');
    Route::post('/login-customer', [AuthCustomerController::class, 'login'])->middleware('throttle:8,1')->name('login-customer');
    Route::get('/me', [AuthCustomerController::class, 'me']);
    Route::post('/logout', [AuthCustomerController::class, 'logout']);
    Route::post('/change-password', [AuthCustomerController::class, 'changePassword']);

    Route::apiResource('contact-us', ContactUsCustomerController::class);
    Route::post('email-subscriber', [EmailSubscriberController::class, 'store']);
    Route::get('contact_us/{id}', [OurProjectController::class, 'store']);
    // Route::get('project/{id}', [OurProjectController::class, 'show']);
    Route::get('project/list', [OurProjectController::class, 'list']);
    Route::apiResource('project', OurProjectController::class);
    Route::apiResource('project', ProjectCustomerController::class);
    Route::apiResource('product', ProductCustomerController::class);
    Route::apiResource('customer-data', CustomerDataController::class);
    Route::apiResource('orders', CustomerOrderController::class);
    Route::apiResource('transactions', CustomerTransactionController::class);
    Route::get('get-province', [CustomerDataController::class, 'getProvince']);
    Route::post('get-city', [CustomerDataController::class, 'getCity']);
    Route::post('get-districts', [CustomerDataController::class, 'getDistricts']);
    Route::post('get-subdistrict', [CustomerDataController::class, 'getSubDistrict']);
    Route::post('get-postal-code', [CustomerDataController::class, 'getPostalCode']);
    Route::post('create-address', [CustomerDataController::class, 'createAddress']);
    Route::get('get-addresses', [CustomerDataController::class, 'getAddresses']);
    Route::post('delete-address', [CustomerDataController::class, 'deleteAddress']);
    Route::get('/check-route', fn() => 'ok')->name('login');
});
